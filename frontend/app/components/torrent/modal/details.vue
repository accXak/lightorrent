<script setup lang="ts">
import type { TorrentDetailsDTO } from '~~/bindings/lightorrent/internal/torrent/models'
import { TorrentInfo, TorrentUpdate } from '~~/bindings/lightorrent/internal/torrent/torrentservice';

const show = ref(false)

useRuntimeHook('torrent:details', async (hash) => {
    await load(hash)
    show.value = true
})

const emit = defineEmits<{
    (e: 'updated'): void
}>()

const data = ref<TorrentDetailsDTO>()
const selectedIndexes = ref<number[]>([])

const isLoadingFiles = ref(false)
const isSubmitting = ref(false)
const errorMessage = ref<string | null>(null)

async function load (hash:string) {
    try {
        data.value = await TorrentInfo(hash)
        selectedIndexes.value = data.value.files?.filter(f => f.selected).map(f => f.index) ?? []
    } catch (err) {
        // 
    }
}

const handleSave = async () => {
    if (!data.value?.files) return
    isSubmitting.value = true

    try {
        const onlyFiles = data.value.files.length > 0 ? selectedIndexes.value : null
        const r = await TorrentUpdate(data.value.hash, onlyFiles)
        show.value = false
        emit('updated')
    } catch (err: any) {
        errorMessage.value = String(err)
    } finally {
        isSubmitting.value = false
    }
}
</script>

<template>
    <Dialog v-model:open="show">
        <ScopedDialogContent class="sm:max-w-xl grid-rows-[auto_minmax(0,1fr)_auto] max-h-[85vh] min-h-0 bg-window-static p-0 gap-0 [&>button]:hidden">
            <div v-if="data?.files" class="flex flex-col gap-2 grow p-3 h-full overflow-hidden">
                <div class="flex gap-2 px-1">
                    {{ data.custom_name }}
                </div>

                <TorrentFiles v-if="data.files.length > 0" v-model="selectedIndexes" :files="data.files" show-progress />

                <div class="flex gap-2 items-center pt-1">
                    <Button type="button" variant="ghost" @click="show = false">
                        {{ $t('cancel') }}
                    </Button>
                    <div class="grow"></div>
                    <Button type="button"
                        :disabled="isSubmitting || (data.files.length > 0 && selectedIndexes.length === 0)"
                        @click="handleSave">
                        {{ $t('save') }}
                    </Button>
                </div>
            </div>
        </ScopedDialogContent>
    </Dialog>
</template>
