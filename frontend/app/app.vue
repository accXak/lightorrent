<script setup lang="ts">
import { onKeyStroke } from '@vueuse/core';
import { useSettingsStore } from './store/settings';

const settings = useSettingsStore()

onKeyStroke(['+'], e => useNuxtApp().callHook('torrent:add'))
const handleKeydown = (e: KeyboardEvent) => {
    const target = e.target as HTMLElement
    if (['INPUT', 'TEXTAREA'].includes(target.tagName) || target.isContentEditable) {
        return
    }

    if (e.key === '+') {
        e.preventDefault()
        useNuxtApp().callHook('torrent:add')
    }
}

onMounted(() => {
    window.addEventListener('keydown', handleKeydown)
})
onUnmounted(() => window.removeEventListener('keydown', handleKeydown))

const theme = computed(() => settings.param.theme || 'dark')
const color = computed(() => `color-${settings.param.color || 0}`)
const frame = computed(() => settings.param.frame ? '' : 'noframe')

useHead({ bodyAttrs: { class: () => [theme, color, frame] } })
</script>

<template>
    <div class="h-screen w-screen overflow-hidden flex flex-col text-foreground select-none bg-window animate-fade-in">
        <Infusion src="/img/infusion.svg" :blur="64" blend-mode="difference" :opacity-dark=".05" :opacity=".05" />

        <WindowTitle />
        
        <main class="flex flex-col h-screen rounded-lg bg-background m-1.5 mt-0 relative max-h-full overflow-hidden">
            <TorrentModalDetails />
            <TorrentModalPreview />
            <TorrentModalDelete />
            <WindowModalAbout />

            <TorrentList />

            <WindowDragger />
            <Toaster :offset="12" />
        </main>

        <SystemNotifier />
    </div>
</template>