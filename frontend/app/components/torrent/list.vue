<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { Events } from '@wailsio/runtime'
import type { TorrentShowDTO } from '~~/bindings/lightorrent/internal/torrent/models'
import { TorrentListDivider, TorrentItem } from '#components'
import { TorrentsList } from '~~/bindings/lightorrent/internal/torrent/torrentservice'

const torrents = ref<TorrentShowDTO[]>([])
const tickTimestamp = ref(Date.now())

let unlistenUpdate: (() => void) | null = null

const refreshList = async () => {
    try {
        torrents.value = await TorrentsList() ?? []
        tickTimestamp.value = Date.now()
    } catch (err) {
        // 
    }
}

type TorrentGroup = 'download' | 'upload' | 'history'

type ListItem =
    | { kind: 'torrent'; key: string; data: TorrentShowDTO }
    | { kind: 'divider'; key: string; group: Exclude<TorrentGroup, 'download'> }

const getGroup = (t: TorrentShowDTO): TorrentGroup => {
    if (!t.size || t.down.bytes < t.size) return 'download'
    if (!t.paused) return 'upload'
    return 'history'
}

const groupOrder: Record<TorrentGroup, number> = {
    download: 0,
    upload: 1,
    history: 2,
}

const flatList = computed<ListItem[]>(() => {
    const sorted = [...torrents.value].sort(
        (a, b) => groupOrder[getGroup(a)] - groupOrder[getGroup(b)]
    )

    const result: ListItem[] = []
    let prevGroup: TorrentGroup | null = null

    for (const torrent of sorted) {
        const currentGroup = getGroup(torrent)

        if (currentGroup !== prevGroup && currentGroup !== 'download') {
            result.push({
                kind: 'divider',
                key: `divider-${currentGroup}`,
                group: currentGroup,
            })
        }

        result.push({
            kind: 'torrent',
            key: torrent.hash,
            data: torrent,
        })

        prevGroup = currentGroup
    }

    return result
})

onMounted(async () => {
    await refreshList()

    unlistenUpdate = Events.On('torrents:updated', (event) => {
        torrents.value = (event.data as TorrentShowDTO[] | null) ?? []
        tickTimestamp.value = Date.now()
    })
})

onUnmounted(() => {
    if (unlistenUpdate) {
        unlistenUpdate()
    }
})
</script>


<template>
    <ScrollArea class="h-full **:data-scrollbarimpl:p-0.5 **:data-scrollbarimpl:py-1.5 **:data-scrollbarimpl:[--border:black]">
        <div class="grid grid-cols-[repeat(auto-fill,minmax(420px,1fr))] p-0.5">
            <Transition name="fade">
                <div v-if="torrents.length === 0"
                    class="absolute w-full h-full flex flex-col gap-1 items-center justify-center text-muted-foreground">
                    <I18nT tag="div" keypath="add_or_drag" class="flex items-center gap-0.5">
                        <template #add>
                            <Icon name="mdi:add" mode="svg" class="size-6" />
                        </template>
                        <template #drag>
                            <Icon name="mdi:select-drag" mode="svg" class="size-6" />
                        </template>
                    </I18nT>
                </div>
            </Transition>
            <TransitionGroup name="fade" @before-leave="onBeforeLeave">
                <component
                    :is="item.kind === 'divider' ? TorrentListDivider : TorrentItem"
                    v-for="item in flatList"
                    :key="item.key"
                    v-bind="item.kind === 'divider'
                        ? { title: $t(`torrent.group.${item.group}`) }
                        : { item: item.data, timestamp: tickTimestamp }"
                />
            </TransitionGroup>
        </div>
    </ScrollArea>
</template>