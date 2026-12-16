<script setup lang="ts">
import type { TorrentShowDTO } from '~~/bindings/lightorrent/internal/torrent/models'
import { TorrentDrop } from '~~/bindings/lightorrent/internal/torrent/torrentservice'

const item = ref<TorrentShowDTO>()
watch(() => item.value, v => v && (show.value = true))
const show = ref(false)
watch(() => show.value, v => !v && setTimeout(() => {
    item.value = undefined
    with_files.value = false
}, 300))

const with_files = ref(false)

const handleForget = async () => {
    if (!item.value) return
    try {
        await TorrentDrop(item.value.hash, with_files.value)
    } catch (err) {
        //
    }
    show.value = false
}

useRuntimeHook('torrent:delete', t => item.value = t)
</script>

<template>
    <Dialog v-model:open="show">
        <ScopedDialogContent class="max-w-120 sm:w-full md:w-auto bg-window-static p-2 [&>button]:hidden">
            <DialogHeader class="p-2 text-start">{{ item?.custom_name || item?.name || item?.hash }}</DialogHeader>

            <div class="flex gap-2">
                <Button @click="show = false" variant="ghost">{{ $t('cancel') }}</Button>
                <div class="grow w-10"></div>
                <Button type="button" variant="secondary" class="justify-start gap-2 px-2.5 select-none"
                    :class="with_files ? 'bg-red-400/10 hover:bg-red-400/5' : ''"
                    @click="with_files = !with_files">
                    <Checkbox v-model="with_files" class="pointer-events-none [&_button[data-state=checked]]:bg-red-400 [&_button[data-state=checked]]:border-red-400" tabindex="-1"
                        :class="with_files ? '' : ''" />
                    <span :class="with_files ? 'text-red-400' : ''">{{ $t('delete.with_files') }}</span>
                </Button>
                <Button @click="handleForget" variant="destructive">{{ $t('delete._') }}</Button>
            </div>
        </ScopedDialogContent>
    </Dialog>
</template>

<style lang="css" scoped>
</style>