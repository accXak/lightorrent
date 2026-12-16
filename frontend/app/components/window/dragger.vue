<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { Events } from '@wailsio/runtime'
import { toast } from 'vue-sonner'
import { ConsumeInitialFiles } from '~~/bindings/lightorrent/internal/torrent/torrentservice'

const { t } = useI18n()

const isDragging = ref(false)
const dragCounter = ref(0)
const anchorRef = ref<HTMLElement | null>(null)

let parentEl: HTMLElement | null = null
let classObserver: MutationObserver | null = null
let unsubscribeWailsDrop: (() => void) | null = null

async function handleTorrentPaths(paths: string[]) {
    for (const filePath of paths) {
        useNuxtApp().callHook('torrent:preview', filePath)
        return
    }
}

async function handleMagnetLink(magnet: string) {
    useNuxtApp().callHook('torrent:preview', magnet)
}

function hasTextPayload(dt: DataTransfer | null): boolean {
    if (!dt) return false
    return dt.types.includes('text/plain') || dt.types.includes('text/uri-list')
}

function onDragEnter(e: DragEvent) {
    if (!hasTextPayload(e.dataTransfer)) return
    e.preventDefault()
    dragCounter.value++
    isDragging.value = true
}

function onDragOver(e: DragEvent) {
    if (!hasTextPayload(e.dataTransfer)) return
    e.preventDefault()
    if (e.dataTransfer) {
        e.dataTransfer.dropEffect = 'copy'
    }
}

function onDragLeave(e: DragEvent) {
    if (!hasTextPayload(e.dataTransfer)) return
    e.preventDefault()
    dragCounter.value = Math.max(0, dragCounter.value - 1)
    if (dragCounter.value === 0) {
        isDragging.value = false
    }
}

async function onDrop(e: DragEvent) {
    if (e.dataTransfer?.files && e.dataTransfer.files.length > 0) return

    e.preventDefault()
    e.stopPropagation()
    dragCounter.value = 0
    isDragging.value = false

    const dt = e.dataTransfer
    if (!dt) return

    const rawText = (dt.getData('text/uri-list') || dt.getData('text/plain') || '').trim()
    if (!rawText) {
        toast.error(t('err.unknown'))
        return
    }

    const magnets = rawText
        .split(/\r?\n/)
        .map((line) => line.trim())
        .filter((line) => line.toLowerCase().startsWith('magnet:'))

    if (magnets.length === 0) {
        toast.error(t('err.no_magnet'))
        return
    }

    for (const magnet of magnets) {
        await handleMagnetLink(magnet)
        return
    }
}

async function onWailsFilesDropped(event: { data: string[] }) {
    dragCounter.value = 0
    isDragging.value = false

    const paths = Array.isArray(event.data) ? event.data : []
    if (paths.length === 0) return
    
    const path = paths[0]
    if (path?.endsWith('.torrent')) handleTorrentPaths([path])
    else if (path?.startsWith('magnet:')) handleMagnetLink(path)
    else toast.error(t('err.unknown'))
}

function resetDrag() {
    dragCounter.value = 0
    isDragging.value = false
}

onMounted(async () => {
    parentEl = anchorRef.value?.parentElement ?? null
    if (!parentEl) return

    if (getComputedStyle(parentEl).position === 'static') {
        parentEl.style.position = 'relative'
    }

    parentEl.setAttribute('data-file-drop-target', '')

    classObserver = new MutationObserver(() => {
        if (!parentEl) return
        const nativeHover = parentEl.classList.contains('file-drop-target-active')
        isDragging.value = nativeHover || dragCounter.value > 0
    })
    classObserver.observe(parentEl, { attributes: true, attributeFilter: ['class'] })

    unsubscribeWailsDrop = Events.On('files:dropped', onWailsFilesDropped)

    parentEl.addEventListener('dragenter', onDragEnter)
    parentEl.addEventListener('dragover', onDragOver)
    parentEl.addEventListener('dragleave', onDragLeave)
    parentEl.addEventListener('drop', onDrop)
    window.addEventListener('blur', resetDrag)
    window.addEventListener('dragend', resetDrag)
    
    const initialPaths = await ConsumeInitialFiles()
    if (initialPaths && initialPaths.length > 0) {
        const path = initialPaths[0]
        if (path?.endsWith('.torrent')) handleTorrentPaths([path])
        if (path?.startsWith('magnet:')) handleMagnetLink(path)
    }
})

onUnmounted(() => {
    classObserver?.disconnect()
    unsubscribeWailsDrop?.()

    if (parentEl) {
        parentEl.removeAttribute('data-file-drop-target')
        parentEl.removeEventListener('dragenter', onDragEnter)
        parentEl.removeEventListener('dragover', onDragOver)
        parentEl.removeEventListener('dragleave', onDragLeave)
        parentEl.removeEventListener('drop', onDrop)
    }

    window.removeEventListener('blur', resetDrag)
    window.removeEventListener('dragend', resetDrag)
})
</script>

<template>
    <span ref="anchorRef" class="hidden" />

    <Transition enter-active-class="transition duration-150 ease-out" enter-from-class="opacity-0 scale-[0.98]"
        enter-to-class="opacity-100 scale-100" leave-active-class="transition duration-100 ease-in"
        leave-from-class="opacity-100 scale-100" leave-to-class="opacity-0 scale-[0.98]">
        <div v-if="isDragging"
            class="absolute inset-0 z-50 flex flex-col items-center justify-center gap-3 rounded-xl border-2 border-dashed border-primary/80 bg-window/85 backdrop-blur-sm pointer-events-none select-none">
            <div class="flex items-center gap-3 text-primary">
                <div class="flex size-10 items-center justify-center">
                    <Icon name="mdi:file-plus-outline" mode="svg" class="size-7" />
                </div>
                <div class="flex size-10 items-center justify-center">
                    <Icon name="mdi:magnet" mode="svg" class="size-6" />
                </div>
            </div>

            <div class="text-center space-y-1 px-4">
                <p class="text-xs text-muted-foreground">
                    <span class="font-mono text-foreground">.torrent</span> / <span
                        class="font-mono text-foreground">magnet:</span>
                </p>
            </div>
        </div>
    </Transition>
</template>
