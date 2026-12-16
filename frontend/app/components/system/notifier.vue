<script setup lang="ts">
import { onMounted, onUnmounted } from 'vue'
import { Events } from '@wailsio/runtime'
import { NotificationMake } from '~~/bindings/lightorrent/internal/torrent/torrentservice'

const { t, te } = useI18n()

const translate = (keyOrText: string, args?: Record<string, unknown>): string => {
    if (!keyOrText) return ''
    const k = `sys.${keyOrText}`
    return te(k) ? t(k, args ?? {}) : keyOrText
}

let unsubscribe: (() => void) | undefined

onMounted(() => {
    unsubscribe = Events.On('system:notification', async (event) => {
        if (!event.data) return
        const [id, title, body, level, args] = event.data as any


        const translatedTitle = translate(title, args)
        const translatedBody = translate(body, args)

        try {
            await NotificationMake(id, translatedTitle, translatedBody, level)
        } catch (err) {
            console.error('[Notifier] Failed to call NotificationMake:', err)
        }
    })
})

onUnmounted(() => {
    if (unsubscribe) {
        unsubscribe()
    }
})
</script>

<template>
    <slot />
</template>
