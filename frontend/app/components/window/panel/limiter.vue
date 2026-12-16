<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { useSettingsStore } from '~/store/settings'

const MB_TO_BYTES = 1024 * 1024

const settings = useSettingsStore()
const limitsInMB = reactive({
    up: settings.param.limits.up / MB_TO_BYTES,
    down: settings.param.limits.down / MB_TO_BYTES,
})
let timer: ReturnType<typeof setTimeout> | null = null

watch(
    () => limitsInMB,
    (v) => {
        if (timer) clearTimeout(timer)

        timer = setTimeout(() => {
            settings.param.limits.up = v.up > 0 ? Math.round(v.up * MB_TO_BYTES) : 0
            settings.param.limits.down = v.down > 0 ? Math.round(v.down * MB_TO_BYTES) : 0
        }, 300)
    },
    { deep: true }
)

watch(() => settings.param.limits, v => {
    !limitsInMB.down && (limitsInMB.down = Math.round(v.down / MB_TO_BYTES * 100) / 100)
    !limitsInMB.up && (limitsInMB.up = Math.round(v.up / MB_TO_BYTES * 100) / 100)
}, { deep: true })

const NODES = [0, 100, 50, 10, 5, 1, 0.01] as const
const SEGMENTS = NODES.length - 1

const scaleMarks = [
    { label: '∞', value: 0, pos: 0 },
    { label: '100', value: 100, pos: (1 / SEGMENTS) * 100 },
    { label: '50', value: 50, pos: (2 / SEGMENTS) * 100 },
    { label: '10', value: 10, pos: (3 / SEGMENTS) * 100 },
    { label: '5', value: 5, pos: (4 / SEGMENTS) * 100 },
    { label: '1', value: 1, pos: (5 / SEGMENTS) * 100 },
]

function valueToPercent(val: number): number {
    if (!val || val <= 0) return 0
    if (val >= 100) return (1 / SEGMENTS) * 100
    if (val <= 0.01) return 100

    for (let i = 1; i < SEGMENTS; i++) {
        const upper = NODES[i]
        const lower = NODES[i + 1]
        if (val <= upper! && val >= lower!) {
            const ratio = (upper! - val) / (upper! - lower!)
            return ((i + ratio) / SEGMENTS) * 100
        }
    }
    return 100
}

function percentToValue(pct: number): number {
    const clamped = Math.max(0, Math.min(100, pct))
    const firstStep = 100 / SEGMENTS

    if (clamped < firstStep * 0.55) return 0
    if (clamped <= firstStep) return 100

    const exactIndex = (clamped / 100) * SEGMENTS
    const idx = Math.min(SEGMENTS - 1, Math.floor(exactIndex))
    const frac = exactIndex - idx

    const upper = NODES[idx]
    const lower = NODES[idx + 1]
    const raw = upper! - frac * (upper! - lower!)

    return Math.max(0.01, Math.round(raw * 100) / 100)
}

const downInput = ref(String(limitsInMB.down ?? 0))
const upInput = ref(String(limitsInMB.up ?? 0))

watch(() => limitsInMB.down, (val) => {
    downInput.value = String(val ?? 0)
})

watch(() => limitsInMB.up, (val) => {
    upInput.value = String(val ?? 0)
})

const downPercent = computed(() => valueToPercent(limitsInMB.down))
const upPercent = computed(() => valueToPercent(limitsInMB.up))

const isDragging = ref<'down' | 'up' | null>(null)
const downTrackRef = ref<HTMLElement | null>(null)
const upTrackRef = ref<HTMLElement | null>(null)

const isSnapping = ref<'down' | 'up' | null>(null)
let snapTimer: ReturnType<typeof setTimeout> | null = null

function triggerSnap(side: 'down' | 'up') {
    isSnapping.value = side
    if (snapTimer) clearTimeout(snapTimer)
    snapTimer = setTimeout(() => {
        isSnapping.value = null
    }, 150)
}

function updateValue(side: 'down' | 'up', val: number) {
    const normalized = val <= 0 ? 0 : Math.min(100, Math.round(val * 100) / 100)
    const prev = limitsInMB[side]

    if ((prev === 0 && normalized > 0) || (prev > 0 && normalized === 0) || !isDragging.value) {
        triggerSnap(side)
    }


    limitsInMB[side] = normalized
}

function handlePointerDown(side: 'down' | 'up', e: PointerEvent) {
    const track = side === 'down' ? downTrackRef.value : upTrackRef.value
    if (!track) return

    isDragging.value = side
        ; (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId)

    const calc = (clientY: number) => {
        const rect = track.getBoundingClientRect()
        const pct = ((clientY - rect.top) / rect.height) * 100
        updateValue(side, percentToValue(pct))
    }

    calc(e.clientY)

    const onMove = (ev: PointerEvent) => calc(ev.clientY)
    const onUp = () => {
        isDragging.value = null
        window.removeEventListener('pointermove', onMove)
        window.removeEventListener('pointerup', onUp)
    }

    window.addEventListener('pointermove', onMove)
    window.addEventListener('pointerup', onUp)
}

function handleWheel(side: 'down' | 'up', e: WheelEvent) {
    if (e.deltaY === 0) return

    const current = limitsInMB[side]
    const scrollingDown = e.deltaY > 0

    if (scrollingDown) {
        if (current <= 0) {
            updateValue(side, 100)
            return
        }
        if (current <= 0.01) return

        const step = getWheelStep(current, 'down')
        const next = Math.max(0.01, Math.round((current - step) * 100) / 100)
        updateValue(side, next)
    } else {
        if (current <= 0) return

        if (current >= 100) {
            updateValue(side, 0)
            return
        }

        const step = getWheelStep(current, 'up')
        const next = Math.min(100, Math.round((current + step) * 100) / 100)
        updateValue(side, next)
    }
}

function getWheelStep(val: number, dir: 'up' | 'down'): number {
    const refVal = dir === 'down' ? val - 0.001 : val

    if (refVal >= 50) return 5
    if (refVal >= 10) return 2
    if (refVal >= 5) return 0.5
    if (refVal >= 1) return 0.2
    if (refVal >= 0.1) return 0.05
    return 0.01
}

function formatBadgeValue(val: number): string {
    if (val >= 10) return String(Math.round(val))
    if (val >= 1) return val.toFixed(1)
    return val.toFixed(2)
}
</script>

<template>
    <Popover>
        <PopoverTrigger as-child>
            <Button variant="ghost" class="p-3 py-0 h-full"
                :class="limitsInMB.up ? (limitsInMB.down ? 'text-yellow-300' : 'text-emerald-400') : (limitsInMB.down ? 'text-blue-400' : ' text-window-foreground/80')">
                <Icon name="mdi:speedometer" class="text-2xl" />
            </Button>
        </PopoverTrigger>

        <PopoverContent side="top" class="mt-1 bg-window-static w-auto p-1 py-0.5 select-none">
            <div class="grid grid-cols-[1fr_65px_1fr] gap-4 items-stretch h-60 my-2">
                <div ref="downTrackRef"
                    class="group relative flex justify-center cursor-pointer touch-none z-10 w-10 -mr-9"
                    @pointerdown="handlePointerDown('down', $event)"
                    @wheel.prevent="handleWheel('down', $event)">
                    <div class="thumb-spring absolute left-0 -translate-y-1/2 pointer-events-none"
                        :class="{ 'thumb-snap': isSnapping === 'down' }" :style="{ top: `${downPercent}%` }">
                        <div class="thumb-pointer-right w-5 h-3.5 shadow-sm flex items-center justify-start transition-colors group-hover:bg-emerald-500"
                            :class="limitsInMB.down === 0 ? 'bg-emerald-400/70' : 'bg-emerald-400'">
                            <Icon name="lucide:arrow-down" class="text-sm text-window mx-[1px]" />
                        </div>
                        <div v-if="limitsInMB.down" class="animate-fade-in animation-duration-[150ms] absolute bottom-full text-xs text-emerald-400">
                            {{ formatBadgeValue(limitsInMB.down) }}
                        </div>
                    </div>
                    <div class="group-hover:bg-emerald-400/50 transition w-px bg-window-foreground/20 -mr-1.5"></div>
                </div>

                <div class="relative h-full">
                    <div v-for="mark in scaleMarks" :key="mark.label"
                        class="absolute inset-x-0 -translate-y-1/2 flex items-center justify-between px-1 text-sm tabular-nums text-window-foreground/70"
                        :style="{ top: `${mark.pos}%` }">
                        <span class="w-3 h-px" :class="mark.value ? ' bg-window-foreground/20' : ''" />
                        <span class=" leading-none" :class="mark.value === 0 ? 'text-xl' : ''">
                            {{ mark.label }}
                        </span>
                        <span class="w-3 h-px" :class="mark.value ? ' bg-window-foreground/20' : ''" />
                    </div>
                    <div
                        class="absolute inset-x-0 -translate-y-1/2 flex items-center justify-center px-1 text-xs tabular-nums text-window-foreground/70 text-center -bottom-3">
                        MB/s
                    </div>
                </div>

                <div ref="upTrackRef"
                    class="group relative flex justify-center cursor-pointer touch-none z-10 w-10 -ml-9"
                    @pointerdown="handlePointerDown('up', $event)"
                    @wheel.prevent="handleWheel('up', $event)">
                    <div class=" thumb-spring absolute right-0 -translate-y-1/2 pointer-events-none"
                        :class="{ 'thumb-snap': isSnapping === 'down' }" :style="{ top: `${upPercent}%` }">
                        <div class="thumb-pointer-left w-5 h-3.5 shadow-sm flex items-center justify-end transition-colors group-hover:bg-blue-500"
                            :class="limitsInMB.up === 0 ? 'bg-blue-400/70' : 'bg-blue-400'">
                            <Icon name="lucide:arrow-up" class="text-sm text-window mx-[1px]" />
                        </div>
                        <div v-if="limitsInMB.up" class="animate-fade-in animation-duration-[150ms] absolute bottom-full right-0 text-xs text-blue-400">
                            {{ formatBadgeValue(limitsInMB.up) }}
                        </div>
                    </div>
                    <div class="group-hover:bg-blue-400/50 transition w-px bg-window-foreground/20 -ml-2"></div>
                </div>
            </div>
        </PopoverContent>
    </Popover>
</template>

<style lang="css" scoped>
.thumb-snap {
    transition: top 140ms cubic-bezier(0.2, 0.9, 0.3, 1);
    will-change: top;
}

.thumb-pointer-right {
    clip-path: polygon(0% 0%, 68% 0%, 100% 50%, 68% 100%, 0% 100%);
    border-radius: 2px 0 0 2px;
}

.thumb-pointer-left {
    clip-path: polygon(32% 0%, 100% 0%, 100% 100%, 32% 100%, 0% 50%);
    border-radius: 0 2px 2px 0;
}
</style>