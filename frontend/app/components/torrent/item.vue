<script setup lang="ts">
import { computed } from 'vue'
import { Browser } from '@wailsio/runtime'
import type { TorrentShowDTO } from '~~/bindings/lightorrent/internal/torrent/models'
import { TorrentReveal, TorrentToggle } from '~~/bindings/lightorrent/internal/torrent/torrentservice';

const props = withDefaults(
    defineProps<{
        item: TorrentShowDTO & {
            initializing?: boolean
        }
        timestamp?: number
        historyLength?: number
        selected?: boolean
    }>(),
    {
        timestamp: 0,
        historyLength: 30,
        selected: false,
    },
)

const emit = defineEmits<{
    (e: 'update'): void
}>()

const isPaused = computed(() => Boolean(props.item.paused))

const formatBytes = (bytes: number): string => {
    if (!bytes || bytes === 0) return '0 B'
    const units = ['B', 'KB', 'MB', 'GB', 'TB']
    const i = Math.floor(Math.log(bytes) / Math.log(1024))
    return `${(bytes / Math.pow(1024, i)).toFixed(2)} ${units[i]}`
}

const handleOpenFolder = async () => {
    try {
        await TorrentReveal(props.item.hash)
    } catch (err) {
        // 
    }
}

const togglePause = async () => {
    try {
        const r = await TorrentToggle(props.item.hash)
        props.item.paused = !r
        emit('update')
    } catch (err) {
        // 
    }
}

const handleForget = async () => {
    useNuxtApp().callHook('torrent:delete', props.item)
}

function showDetails () { useNuxtApp().callHook('torrent:details', props.item.hash) }

const completed = computed(() => props.item.size > 0 && props.item.down.bytes >= props.item.size)

const time = computed(() => {
    const t = props.item.down.eta ?? 0
    return {
        h: Math.floor(t / 60 / 60),
        m: Math.floor((t / 60) % 60),
        s: Math.floor(t % 60),
    }
})

const progress_colors = {
    active: '[--primary:var(--color-emerald-500)]',
    completed: '[--primary:var(--color-blue-500)]',
    paused: '[--primary:var(--color-gray-400)]',
}
const progress_bg = {
    active: 'bg-emerald-500/30',
    completed: 'bg-blue-500/30',
    paused: 'bg-gray-400/30',
}
</script>

<template>
    <article
        class="group w-full p-1.5 rounded-md text-card-foreground flex flex-col transition-colors hover:bg-window-static"
        :class="{ 'border-primary ring-1 ring-primary/30': selected }"
        @click="showDetails" @contextmenu.stop.prevent="showDetails">
        <div class="flex items-stretch">
            <Button type="button" :variant="isPaused ? 'outline' : 'secondary'"
                class="size-16 rounded-sm shrink-0 flex items-center justify-center p-0"
                :disabled="item.initializing" @click.stop="togglePause">
                <Icon v-if="item.initializing" mode="svg" name="lucide:loader-2"
                    class="size-6 animate-spin text-muted-foreground" />
                <Icon v-else :name="isPaused ? 'mdi:play' : 'mdi:pause'" class="size-6" mode="svg"
                    :class="isPaused ? 'text-primary/50' : 'text-foreground/50'" />
            </Button>

            <div class="h-16 w-full max-w-full rounded-md flex flex-col relative overflow-hidden pl-2">
                <header class="flex items-center min-w-0 w-full max-w-full z-1">
                    <Button type="button" variant="ghost"
                        class="text-foreground/80 h-auto py-1 px-1.5! gap-1.5 -ml-1 max-w-full min-w-0 shrink rounded-sm"
                        @click.stop="handleOpenFolder">
                        <span class="font-medium text-sm truncate select-text shadowed">
                            {{ item.custom_name || item.name || item.hash }}
                        </span>
                        <Icon name="lucide:folder-open" mode="svg" class="size-4 shadowed" />
                    </Button>

                    <div class="grow"></div>

                    <Button type="button" size="icon" variant="ghost"
                        class="opacity-0 group-hover:opacity-100 transition size-7 text-muted-foreground hover:text-red-500 shrink-0 rounded-sm shadowed"
                        @click.stop="handleForget">
                        <Icon name="mdi:close" mode="svg" class="size-5" />
                    </Button>
                </header>

                <div class="grow"></div>

                <div class="flex flex-col items-end justify-center tabular-nums gap-1 p-1 w-full text-xs shadowed z-1 font-bold">
                    <Transition name="fade">
                        <div v-if="!item.paused && item.down.eta && item.size > item.down.bytes" class="flex -mt-2 -mb-1.5 text-emerald-600">
                            {{ `${time.h < 10 ? '0' : ''}${time.h}` }}:{{ `${time.m < 10 ? '0' : ''}${time.m}` }}:{{ `${time.s < 10 ? '0' : ''}${time.s}` }}
                        </div>
                    </Transition>
                    
                    <TransitionGroup tag="div" name="fade" class="flex gap-1 w-full" @before-leave="onBeforeLeave">
                        <span class="opacity-70" key="s" v-if="item.size > item.down.bytes">{{ formatBytes(item.down.bytes) }} / </span>
                        <span class="opacity-70" key="s2">{{ formatBytes(item.size) }}</span>
                        <span v-if="completed && item.up.bytes" key="transferred" class="pl-1 inline-flex items-center gap-0.5 text-blue-500">
                            {{ formatBytes(item.up.bytes) }}
                        </span>
                        <div class="grow" key="g"></div>
                        <span v-if="item.up.speed" key="up" class="inline-flex items-center gap-0.5 text-blue-500 backdrop-blur-sm pr-1 rounded-sm">
                            <Icon name="lucide:arrow-up" class="text-base" />
                            {{ formatBytes(item.up.speed) }}/s
                        </span>
                        <span v-if="item.down.speed" key="down" class="inline-flex items-center gap-0.5 text-emerald-500 backdrop-blur-sm rounded-sm">
                            <Icon name="lucide:arrow-down" class="text-base" />
                            {{ formatBytes(item.down.speed) }}/s
                        </span>
                    </TransitionGroup>
                </div>

                <Progress :model-value="item.down.bytes / item.size * 100" class="h-0.5 mb-0.5 z-1 rounded-xs opacity-80"
                    :class="[
                        item.paused ? progress_colors.paused : (completed ? progress_colors.completed : progress_colors.active),
                        item.paused ? progress_bg.paused : (completed ? progress_bg.completed : progress_bg.active),
                    ]" />

                <TorrentItemCharts :download-speed-bps="item.down.speed" :upload-speed-bps="item.up.speed"
                    :timestamp="timestamp" class="absolute top-0 left-2 bottom-1 w-full h-auto" />
            </div>
        </div>

        <p v-if="item.error" class="text-xs text-destructive truncate select-text" :title="item.error">
            {{ item.error }}
        </p>
    </article>
</template>

<style lang="css" scoped>
.shadowed {
    filter: drop-shadow(0 0 3px var(--window));
}
</style>
