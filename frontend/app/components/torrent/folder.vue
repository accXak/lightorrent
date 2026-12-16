<script setup lang="ts">
import { Dialogs } from '@wailsio/runtime';
import { useSettingsStore } from '~/store/settings';

const { t } = useI18n()

const settings = useSettingsStore()

const folders = computed(() => {
    return settings.param.dirs?.length
        ? settings.param.dirs
        : [settings.param.defaultDir]
})

const model = defineModel<string>({ default: '' })
watch(() => model.value, v => settings.dir.add(v))

const emit = defineEmits<{
    browse: []
}>()

const open = ref(false)

watchEffect(() => {
    if (!model.value && folders.value.length > 0) {
        model.value = settings.param.lastDir || (folders.value[0] ?? '')
    }
})

function parsePath(fullPath: string) {
    if (!fullPath) {
        return { name: 'Error', parent: '' }
    }
    const cleanPath = fullPath.replace(/[/\\]+$/, '') || fullPath
    const parts = cleanPath.split(/[/\\]/)
    const name = parts.pop() || cleanPath
    const parent = parts.join('/')

    return { name, parent: parent ? parent + '/' : t('files.folder.root')}
}

const currentFolder = computed(() => parsePath(model.value))

const parsedFolders = computed(() =>
    folders.value.map(path => ({
        fullPath: path,
        ...parsePath(path),
    }))
)

function selectFolder(path: string) {
    model.value = path
    open.value = false
}

function forgetDir (path:string) { settings.dir.remove(path) }

const handlePickSaveDir = async () => {
    open.value = false
    try {
        const dir = await Dialogs.OpenFile({
            Title: t('files.folder.select'),
            CanChooseDirectories: true,
            CanChooseFiles: false,
            AllowsMultipleSelection: false,
            Directory: model.value || undefined,
        })
        if (dir && typeof dir === 'string') {
            model.value = dir.trim()
        }
    } catch (err: any) {
        const msg = String(err)
        if (!msg.includes('cancelled') && !msg.includes('canceled')) {
            // errorMessage.value = msg
        }
    }
}
</script>

<template>
    <Popover v-model:open="open">
        <PopoverTrigger as-child>
            <Button variant="outline"
                class="h-auto justify-between px-3 py-1 text-left font-normal">
                <div class="flex min-w-0 items-center gap-3">
                    <Icon name="lucide:folder" mode="svg" class="size-5 shrink-0 text-muted-foreground" />
                    <div class="flex min-w-0 flex-col">
                        <span class="truncate text-sm font-medium leading-tight">
                            {{ currentFolder.name }}
                        </span>
                        <span v-if="currentFolder.parent" class="truncate text-xs text-muted-foreground">
                            {{ currentFolder.parent }}
                        </span>
                    </div>
                </div>
            </Button>
        </PopoverTrigger>

        <PopoverContent align="end" class="bg-window-static p-1 grid grid-rows-[auto_minmax(0,1fr)_auto] min-h-0 max-h-[55vh] h-auto overflow-hidden">
            <div class="flex flex-col h-full min-h-0">
                <ScrollArea class="min-h-0 overflow-hidden **:data-scrollbarimpl:w-1 **:data-scrollbarimpl:p-0">
                    <div class="flex flex-col gap-0.5">
                        <div v-for="item in parsedFolders" :key="item.fullPath" type="button"
                            class="group flex w-full items-center gap-3 cursor-default rounded-sm px-2.5 py-1 pr-1 text-left transition-colors hover:bg-accent hover:text-accent-foreground"
                            :class="{ 'bg-accent/60': model === item.fullPath }" @click="selectFolder(item.fullPath)">
                            <Icon name="lucide:folder" mode="svg" class="size-5 shrink-0 text-muted-foreground" />
                            <div class="flex min-w-0 flex-1 flex-col">
                                <span class="truncate text-sm font-medium leading-tight">
                                    {{ item.name }}
                                </span>
                                <span class="truncate text-xs text-muted-foreground">
                                    {{ item.parent }}
                                </span>
                            </div>
                            <Icon name="mdi:check" mode="svg" v-if="model === item.fullPath" class="size-4 shrink-0 text-primary mr-2" />
                            <Button v-else-if="folders.length > 1" variant="ghost" @click.stop="forgetDir(item.fullPath)"
                                class="opacity-0 group-hover:opacity-100 transition p-2.5 hover:bg-red-400/10 hover:text-red-400 rounded-xs">
                                <Icon name="mdi:close" />
                            </Button>
                        </div>
                        <div v-if="parsedFolders.length === 0" class="px-3 py-4 text-center text-xs text-muted-foreground">
                            {{ $t('empty') }}
                        </div>
                    </div>
                </ScrollArea>
                <div class="mt-1 border-t pt-1 shrink-0">
                    <Button variant="ghost" size="sm" class="w-full rounded-sm justify-start gap-2 font-normal" @click="handlePickSaveDir">
                        <Icon name="lucide:folder-open" mode="svg" class="size-4 text-muted-foreground" />
                        {{ $t('browse') }}...
                    </Button>
                </div>
            </div>
        </PopoverContent>
    </Popover>
</template>
