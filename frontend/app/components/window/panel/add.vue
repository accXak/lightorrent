<script setup lang="ts">
import { Dialogs } from '@wailsio/runtime'

const { t } = useI18n()

const isOpen = defineModel<boolean>('open', { default: false })
useRuntimeHook('torrent:add', () => isOpen.value = true)

const emit = defineEmits<{
    (e: 'submit', source: string): void
}>()

const magnetInput = ref('')
const errorMessage = ref<string | null>(null)

watch(isOpen, (val) => {
    if (val) {
        magnetInput.value = ''
        errorMessage.value = null
    }
})

const handlePickFile = async () => {
    errorMessage.value = null
    isOpen.value = false
    try {
        const selected = await Dialogs.OpenFile({
            Title: t('torrent.select_file'),
            CanChooseFiles: true,
            CanChooseDirectories: false,
            AllowsMultipleSelection: false,
            Filters: [
                {
                    DisplayName: t('torrent.select_file_ext'),
                    Pattern: '*.torrent',
                },
            ],
        })

        if (selected && typeof selected === 'string') {
            submit(selected)
        }
    } catch (err: any) {
        const msg = String(err)
        if (!msg.includes('cancelled') && !msg.includes('canceled')) {
            errorMessage.value = msg
        }
    }
}

const handleConfirmMagnet = (paste = '') => {
    const value = paste || magnetInput.value.trim()
    if (!value) {
        //
        return
    }

    isOpen.value = false
    submit(value)
}

const handlePasteMagnet = async () => {
    const value = await window.navigator.clipboard.readText()
    if (value) handleConfirmMagnet(value)
}

function submit(value: string) {
    emit('submit', value)
    useNuxtApp().callHook('torrent:preview', value)
}
</script>

<template>
    <Popover v-model:open="isOpen">
        <PopoverTrigger>
            <Button variant="ghost" class="p-3 h-full text-window-foreground/80"><Icon name="mdi:add" class="text-2xl" /></Button>
        </PopoverTrigger>
        <PopoverContent class="mt-1 bg-window-static p-1 flex flex-col gap-1">
            <InputGroup class="h-12">
                <InputGroupAddon class="text-xl px-2.5">
                    <Icon name="mdi:magnet" />
                </InputGroupAddon>
                <InputGroupInput :placeholder="$t('magnet_link')" autofocus v-model="magnetInput" @keyup.enter="handleConfirmMagnet()" class="px-0!" />
                <InputGroupAddon align="inline-end" class="p-0.5 px-2 h-full">
                    <InputGroupButton v-if="magnetInput.trim()" class="h-full" @click="handleConfirmMagnet()">{{ $t('add') }}</InputGroupButton>
                    <InputGroupButton v-else class="h-full" @click="handlePasteMagnet">{{ $t('paste') }}</InputGroupButton>
                </InputGroupAddon>
            </InputGroup>

            <Button class="w-full h-12" variant="outline" @click="handlePickFile" size="lg">
                <Icon name="mdi:file-plus-outline" class="text-xl" />
                {{ $t('torrent.select_file') }}
            </Button>
        </PopoverContent>
    </Popover>
</template>

<style lang="css" scoped>
</style>