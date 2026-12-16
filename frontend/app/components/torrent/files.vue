<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import type { TorrentFileDTO } from '~~/bindings/lightorrent/internal/torrent/models'

export interface FileTreeInput extends TorrentFileDTO {
    progressPercent?: number
}

interface TreeNode {
    key: string
    name: string
    isFolder: boolean
    depth: number
    length: number
    fileIndex?: number
    progressPercent?: number
    fileIndices: number[]
    children: TreeNode[]
}

interface FlatRow {
    key: string
    name: string
    isFolder: boolean
    depth: number
    length: number
    fileIndex?: number
    progressPercent?: number
    fileIndices: number[]
}

const props = withDefaults(
    defineProps<{
        files: FileTreeInput[]
        showProgress?: boolean
    }>(),
    {
        showProgress: false,
    },
)

const selected = defineModel<number[]>({ default: () => [] })

watch(
    () => props.files,
    (newFiles) => {
        if (newFiles.length > 0 && selected.value.length === 0) {
            selected.value = newFiles.map((f) => f.index)
        }
    },
    { immediate: true },
)

const collapsedFolders = ref<Set<string>>(new Set())
const selectedSet = computed(() => new Set(selected.value))

const rootNodes = computed<TreeNode[]>(() => {
    interface RawNode extends Omit<TreeNode, 'children'> {
        completed: number
        childrenMap: Map<string, RawNode>
    }

    const root = new Map<string, RawNode>()

    for (const file of props.files) {
        const rawPath = file.path.replace(/\\/g, '/')
        const parts = rawPath.split('/').filter(Boolean)
        if (parts.length === 0) continue

        let currentLevel = root
        let currentKey = ''

        for (let i = 0; i < parts.length; i++) {
            const part = parts[i]!
            const isLast = i === parts.length - 1
            currentKey = currentKey ? `${currentKey}/${part}` : part

            let node = currentLevel.get(part)
            if (!node) {
                node = {
                    key: currentKey,
                    name: part,
                    isFolder: !isLast,
                    depth: i,
                    length: 0,
                    completed: 0,
                    fileIndex: isLast ? file.index : undefined,
                    progressPercent: 0,
                    fileIndices: [],
                    childrenMap: new Map(),
                }
                currentLevel.set(part, node)
            }

            node.length += file.length
            node.completed += file.completed
            node.fileIndices.push(file.index)

            currentLevel = node.childrenMap
        }
    }

    const finalizeAndSort = (map: Map<string, RawNode>): TreeNode[] => {
        return Array.from(map.values())
            .sort((a, b) => {
                if (a.isFolder !== b.isFolder) return a.isFolder ? -1 : 1
                return a.name.localeCompare(b.name, undefined, { numeric: true })
            })
            .map(({ childrenMap, completed, ...rest }) => ({
                ...rest,
                progressPercent: rest.length > 0 ? Math.floor((completed / rest.length) * 100) : 100,
                children: finalizeAndSort(childrenMap),
            }))
    }

    return finalizeAndSort(root)
})

const allFolderKeys = computed<string[]>(() => {
    const keys: string[] = []
    const walk = (nodes: TreeNode[]) => {
        for (const node of nodes) {
            if (node.isFolder) {
                keys.push(node.key)
                walk(node.children)
            }
        }
    }
    walk(rootNodes.value)
    return keys
})

const visibleRows = computed<FlatRow[]>(() => {
    const rows: FlatRow[] = []

    const flatten = (nodes: TreeNode[]) => {
        for (const node of nodes) {
            rows.push({
                key: node.key,
                name: node.name,
                isFolder: node.isFolder,
                depth: node.depth,
                length: node.length,
                fileIndex: node.fileIndex,
                progressPercent: node.progressPercent,
                fileIndices: node.fileIndices,
            })

            if (node.isFolder && !collapsedFolders.value.has(node.key)) {
                flatten(node.children)
            }
        }
    }

    flatten(rootNodes.value)
    return rows
})

const getRowCheckedState = (row: FlatRow): boolean | 'indeterminate' => {
    if (!row.isFolder && row.fileIndex !== undefined) {
        return selectedSet.value.has(row.fileIndex)
    }

    let selectedCount = 0
    for (const idx of row.fileIndices) {
        if (selectedSet.value.has(idx)) selectedCount++
    }

    if (selectedCount === 0) return false
    if (selectedCount === row.fileIndices.length) return true
    return 'indeterminate'
}

const toggleRowSelection = (row: FlatRow) => {
    const next = new Set(selected.value)
    const shouldSelect = getRowCheckedState(row) !== true

    for (const idx of row.fileIndices) {
        if (shouldSelect) {
            next.add(idx)
        } else {
            next.delete(idx)
        }
    }

    selected.value = Array.from(next).sort((a, b) => a - b)
}

const toggleFolder = (key: string) => {
    const next = new Set(collapsedFolders.value)
    if (next.has(key)) {
        next.delete(key)
    } else {
        next.add(key)
    }
    collapsedFolders.value = next
}

const expandAll = () => {
    collapsedFolders.value = new Set()
}

const collapseAll = () => {
    collapsedFolders.value = new Set(allFolderKeys.value)
}

const selectAll = () => {
    selected.value = props.files.map((f) => f.index)
}

const deselectAll = () => {
    selected.value = []
}

const selectedBytes = computed(() =>
    props.files
        .filter((f) => selectedSet.value.has(f.index))
        .reduce((acc, f) => acc + f.length, 0),
)

const totalBytes = computed(() =>
    props.files.reduce((acc, f) => acc + f.length, 0),
)

const formatBytes = (bytes: number): string => {
    if (!bytes || bytes === 0) return '0 B'
    const units = ['B', 'KB', 'MB', 'GB', 'TB']
    const i = Math.floor(Math.log(bytes) / Math.log(1024))
    return `${(bytes / Math.pow(1024, i)).toFixed(2)} ${units[i]}`
}
</script>

<template>
    <div class="flex flex-col border rounded-md bg-input min-h-0">

        <ScrollArea class="flex-1 min-h-40">
            <div v-for="row in visibleRows" :key="row.key"
                class="flex items-center gap-2 pr-3 text-xs hover:bg-accent/50 transition-colors"
                :style="{ paddingLeft: `${row.depth * 16 + 8}px` }">

                <button v-if="row.isFolder" type="button" tabindex="-1"
                    class="size-4 inline-flex items-center justify-center text-muted-foreground hover:text-foreground shrink-0"
                    @click="toggleFolder(row.key)">
                    <Icon :name="collapsedFolders.has(row.key) ? 'lucide:chevron-right' : 'lucide:chevron-down'"
                        mode="svg" class="size-3.5" />
                </button>
                <span v-else class="size-4 shrink-0" />

                <Icon :name="row.isFolder ? 'lucide:folder' : 'lucide:file'" mode="svg" class="size-4 shrink-0"
                    :class="row.isFolder ? 'text-accent-foreground' : 'text-muted-foreground'" />

                <span class="flex-1 py-1.5 truncate cursor-pointer" :class="{ 'font-medium': row.isFolder }"
                    :title="row.name" @click="row.isFolder ? toggleFolder(row.key) : toggleRowSelection(row)">
                    {{ row.name }}
                </span>

                <span v-if="showProgress && row.progressPercent"
                    class="text-muted-foreground tabular-nums shrink-0 w-12 text-right"
                    :class="row.isFolder ? 'text-muted-foreground/50' : 'text-muted-foreground'">
                    <Icon name="mdi:check" v-if="row.progressPercent >= 100" />
                    <span v-else>{{ row.progressPercent }}%</span>
                </span>

                <span class="text-muted-foreground tabular-nums shrink-0 w-20 text-right">
                    {{ formatBytes(row.length) }}
                </span>

                <Checkbox tabindex="-1" :model-value="getRowCheckedState(row)"
                    @update:model-value="toggleRowSelection(row)" />
            </div>
        </ScrollArea>

        <div class="flex flex-wrap items-center justify-end gap-2 text-xs mx-1 py-1 border-t">
            <TransitionGroup tag="div" name="fade" v-if="files.length > 0" class="flex gap-1"
                @before-leave="onBeforeLeave">
                <Button key="expand" v-if="allFolderKeys.length > 0 && collapsedFolders.size" type="button" size="sm" variant="ghost"
                    class="h-7 px-2 text-xs" @click="expandAll">
                    <Icon name="lucide:chevrons-up-down" class="size-3.5 mr-1" />
                    {{ $t('files.expand') }}
                </Button>
                <Button key="collapse" v-else-if="allFolderKeys.length > 0" type="button" size="sm" variant="ghost" class="h-7 px-2 text-xs"
                    @click="collapseAll">
                    <Icon name="lucide:chevrons-down-up" class="size-3.5 mr-1" />
                    {{ $t('files.collapse') }}
                </Button>

                <Button key="all" v-if="selected.length < files.length" type="button" size="sm" variant="ghost"
                    class="h-7 px-2 text-xs" @click="selectAll">
                    <Icon name="lucide:check-square" class="size-3.5 mr-1" />
                    {{ $t('files.select_all') }}
                </Button>
                <Button key="deselect" v-else type="button" size="sm" variant="ghost" class="h-7 px-2 text-xs"
                    @click="deselectAll">
                    <Icon name="lucide:square" class="size-3.5 mr-1" />
                    {{ $t('files.deselect') }}
                </Button>
            </TransitionGroup>

            <div class="grow"></div>

            <span class="text-muted-foreground p-1">
                {{ selected.length }} / {{ files.length }} ({{ formatBytes(selectedBytes) }} {{ $t('files.of') }} {{
                    formatBytes(totalBytes) }})
            </span>
        </div>
    </div>
</template>
