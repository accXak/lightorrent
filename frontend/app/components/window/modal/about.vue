<script setup lang="ts">
import { Browser } from '@wailsio/runtime'

const show = ref(false)

const bnb = ref('0x7Cb750DD9302e1E76353696dB92dD5c89e6C723F')

const copied = ref(false)
function copy () {
    window.navigator.clipboard.writeText(bnb.value)
    copied.value = true
    setTimeout(() => copied.value = false, 1000)
}

function git () {
    Browser.OpenURL('https://github.com/accxak/lightorrent')
}

useRuntimeHook('about:show', () => show.value = true)
</script>

<template>
    <Dialog v-model:open="show">
        <ScopedDialogContent class="min-w-70 w-auto gap-2 bg-window-static p-0">
            <DialogHeader class="p-3.5 text-left">
                <DialogTitle>
                    <div class="font-semibold">
                        Lightorrent
                        <small class="opacity-70">v0.9 by accxak</small>
                    </div>
                </DialogTitle>
                <DialogDescription>{{ $t('about.desc') }}</DialogDescription>
            </DialogHeader>

            <DialogFooter class="p-1 justify-between sm:justify-between flex-row">
                <Button variant="link" @click="git">
                    <Icon name="mdi:github" class="text-xl" />
                    GitHub
                </Button>
                <Dialog>
                    <DialogTrigger as-child>
                        <Button variant="ghost" class="opacity-70">
                            <Icon name="mdi:heart" class="text-base" />
                            {{ $t('about.support') }}
                        </Button>
                    </DialogTrigger>
                    <DialogContent side="top" class="w-auto p-2 gap-1 flex flex-col bg-window-static cursor-pointer [&>button]:hidden" @click="copy">
                        <div class="flex justify-between px-1">
                            <div class="text-sm">BNB Smart Chain (BEP20)</div>
                            <Icon v-if="copied" name="lucide:check" class="text-base" />
                            <Icon v-else name="mdi:content-copy" />
                        </div>
                        <Qrcode :value="bnb" variant="dots" class="w-auto rounded-sm overflow-hidden" white-color="var(--background)" black-color="var(--foreground)" />
                        <div class="px-1 text-xs font-mono">{{ bnb }}</div>
                    </DialogContent>
                </Dialog>
            </DialogFooter>
        </ScopedDialogContent>
    </Dialog>
</template>

<style lang="css" scoped>
</style>