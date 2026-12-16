<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { Dialogs } from '@wailsio/runtime'
import type { TorrentFileDTO } from '~~/bindings/lightorrent/internal/torrent/models'
import { toast } from 'vue-sonner';
import { TorrentAdd, TorrentPreview } from '~~/bindings/lightorrent/internal/torrent/torrentservice';

const show = ref(false)
const source = ref<string>()

useRuntimeHook('torrent:preview', (src) => {
    if (!src.startsWith('magnet:') && !src.endsWith('.torrent'))
        return toast.error($t('err.source'))
    source.value = src
    show.value = true
})

watch(
    () => show.value,
    (v) => {
        if (!v) {
            setTimeout(() => {
                source.value = undefined
            }, 300)
        } else {
            isSubmitting.value = false
        }
    },
)

const emit = defineEmits<{
    (e: 'added'): void
}>()

const torrentName = ref('')
const savePath = ref('')
const startPaused = ref(false)
const files = ref<TorrentFileDTO[]>([])
const selectedIndexes = ref<number[]>([])

const isLoadingFiles = ref(false)
const isSubmitting = ref(false)
const errorMessage = ref<string | null>(null)

const isMagnet = computed(() =>
    Boolean(source.value?.trim().startsWith('magnet:')),
)

const extractMagnetName = (magnetUrl: string): string => {
    try {
        const url = new URL(magnetUrl.trim())
        const dn = url.searchParams.get('dn')
        return dn ? decodeURIComponent(dn.replace(/\+/g, ' ')) : 'Magnet'
    } catch {
        return 'Magnet'
    }
}

watch(
    () => source.value,
    async (src) => {
        if (!src) return

        files.value = []
        selectedIndexes.value = []
        errorMessage.value = null
        startPaused.value = false

        if (src.trim().startsWith('magnet:')) {
            torrentName.value = extractMagnetName(src)
        } else {
            torrentName.value = ''
        }

        isLoadingFiles.value = true
        try {
            const preview = await TorrentPreview(src)
            if (source.value === src) {
                if (!torrentName.value || torrentName.value === 'Magnet') {
                    torrentName.value = preview.name
                }
                const previewFiles = preview.files ?? []
                files.value = previewFiles
                selectedIndexes.value = previewFiles.map((f) => f.index)
            }
        } catch (err: any) {
            toast.error(goError(err.message))
            if (!src.trim().startsWith('magnet:')) {
                errorMessage.value = String(err)
            }
        } finally {
            isLoadingFiles.value = false
        }
    },
)

const handleConfirmAdd = async () => {
    if (!source.value || !savePath.value.trim()) return

    isSubmitting.value = true
    errorMessage.value = null

    try {
        const onlyFiles = files.value.length > 0 ? selectedIndexes.value : null

        const r = await TorrentAdd(
            source.value,
            savePath.value.trim(),
            torrentName.value.trim(),
            startPaused.value,
            onlyFiles ?? [],
        )

        show.value = false
        emit('added')
    } catch (err: any) {
        toast.error(goError(err.message))
    } finally {
        isSubmitting.value = false
    }
}
</script>

<template>
    <Dialog v-model:open="show">
        <ScopedDialogContent @interact-outside.prevent
            class="sm:max-w-xl grid-rows-[auto_minmax(0,1fr)_auto] max-h-[85vh] min-h-0 bg-window-static p-0 gap-0 [&>button]:hidden">
            <div class="flex flex-col gap-2 grow p-3 h-full overflow-hidden">
                <div class="flex gap-2">
                    <Input id="torrent-name" v-model="torrentName" :placeholder="$t('torrent.name')"
                        class="grow h-full" />
                    <TorrentFolder v-model="savePath" />
                </div>

                <TorrentFiles v-if="files.length > 0" v-model="selectedIndexes" :files="files" />

                <div v-else-if="isLoadingFiles && isMagnet"
                    class="flex items-center gap-2 text-xs text-muted-foreground py-1">
                    <Icon name="lucide:loader-2" mode="svg" class="size-3.5 animate-spin" />
                    <span>{{ $t('torrent.getting_data') }}...</span>
                </div>

                <div class="flex gap-2 items-center pt-1">
                    <Button type="button" variant="ghost" @click="show = false">
                        {{ $t('cancel') }}
                    </Button>
                    <div class="grow"></div>
                    <Button variant="secondary" class="px-3"
                        :class="startPaused ? '' : 'text-emerald-500 bg-emerald-500/10 hover:bg-emerald-500/5'"
                        @click="startPaused = !startPaused">
                        <Icon v-if="startPaused" name="mdi:pause" />
                        <Icon v-else name="mdi:play" />
                    </Button>
                    <Button type="button"
                        :class="startPaused ? '' : 'bg-emerald-500 hover:bg-emerald-500/90'"
                        :disabled="isSubmitting || !savePath.trim() || (files.length > 0 && selectedIndexes.length === 0)"
                        @click="handleConfirmAdd">
                        {{ isSubmitting ? $t('adding') : $t('add') }}
                    </Button>
                </div>
            </div>
        </ScopedDialogContent>
    </Dialog>
</template>
