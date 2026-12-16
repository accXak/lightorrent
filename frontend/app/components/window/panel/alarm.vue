<script setup lang="ts">
import { Events } from '@wailsio/runtime'
import { toast } from '~/components/ui/toaster'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { TorrentService } from '~~/bindings/lightorrent/internal/torrent'

type PowerMode = 'shutdown' | 'sleep' | 'hibernate' | null

const open = ref(false)
const powerMode = ref<PowerMode>(null)
const timerSeconds = ref<number>(0)

let silenceTimeout: ReturnType<typeof setTimeout> | null = null
let offPowerEvent: (() => void) | null = null
let offTimerEvent: (() => void) | null = null

const options: { value: Exclude<PowerMode, null>; icon: any }[] = [
    { value: 'shutdown', icon: 'lucide:power' },
    { value: 'sleep', icon: 'lucide:moon' },
    { value: 'hibernate', icon: 'lucide:pause-circle' },
]

const activeOption = computed(() =>
    options.find((item) => item.value === powerMode.value) ?? null
)

const resetSilenceWatchdog = () => {
    if (silenceTimeout) {
        clearTimeout(silenceTimeout)
        silenceTimeout = null
    }
    if (timerSeconds.value > 0) {
        silenceTimeout = setTimeout(() => {
            timerSeconds.value = 0
            silenceTimeout = null
        }, 2000)
    }
}

const selectMode = async (mode: Exclude<PowerMode, null>) => {
    try {
        const res = await TorrentService.PowerToggle(mode)
        powerMode.value = (res as PowerMode) ?? null
        if (!powerMode.value) {
            timerSeconds.value = 0
            resetSilenceWatchdog()
        }
        open.value = false
    } catch (err: any) {
        toast.error(goError(err.message))
    }
}

const disablePower = async () => {
    try {
        await TorrentService.PowerToggle('')
        powerMode.value = null
        timerSeconds.value = 0
        resetSilenceWatchdog()
        open.value = false
    } catch (err: any) {
        toast.error(goError(err.message))
    }
}

onMounted(async () => {
    try {
        powerMode.value = ((await TorrentService.PowerStatus()) as PowerMode) ?? null
    } catch {
        //
    }

    offPowerEvent = Events.On('power:status', (ev) => {
        powerMode.value = (ev.data as PowerMode) ?? null
        if (!powerMode.value) {
            timerSeconds.value = 0
            resetSilenceWatchdog()
        }
    })

    offTimerEvent = Events.On('power:timer', (ev) => {
        const val = Number(ev.data ?? 0)
        timerSeconds.value = val > 0 ? val : 0
        resetSilenceWatchdog()
    })
})

onUnmounted(() => {
    if (silenceTimeout) clearTimeout(silenceTimeout)
    offPowerEvent?.()
    offTimerEvent?.()
})
</script>

<template>
    <Popover v-model:open="open">
        <PopoverTrigger as-child>            
            <Button variant="ghost" class="p-3 h-full relative"
                :class="powerMode ? 'text-yellow-400 hover:text-yellow-500 hover:bg-yellow-500/5' : 'text-window-foreground/80'">
                <Icon :name="activeOption?.icon ?? 'mdi:alarm'" class="text-2xl" :class="timerSeconds > 0 ? 'opacity-30' : ''" />
                <span v-if="timerSeconds > 0" class="tabular-nums font-medium absolute top-0 left-0 w-full h-full flex items-center justify-center">
                    {{ timerSeconds }}
                </span>
            </Button>
        </PopoverTrigger>

        <PopoverContent class="mt-1 w-56 p-1 bg-window-static">
            <div class="px-3 py-1.5 text-xs font-medium text-muted-foreground">
                {{ $t('alarm.title') }}
            </div>

            <div class="flex flex-col gap-0.5">
                <Button v-for="item in options" :key="item.value"
                    :variant="powerMode === item.value ? 'secondary' : 'ghost'" size="lg"
                    class="rounded-sm w-full justify-start gap-2 font-normal" @click="selectMode(item.value)">
                    <Icon :name="item.icon" mode="svg" class="size-5 shrink-0" />
                    <span class="truncate">{{ $t(`alarm.${item.value}`) }}</span>
                </Button>

                <template v-if="powerMode">
                    <div class="border-t"></div>
                    <Button variant="ghost" size="lg"
                        class="rounded-sm w-full justify-start gap-2 font-normal text-muted-foreground hover:text-foreground"
                        @click="disablePower">
                        <Icon name="mdi:cancel" mode="svg" class="size-5 shrink-0" />
                        <span>{{ $t('disable') }}</span>
                    </Button>
                </template>
            </div>
        </PopoverContent>
    </Popover>
</template>
