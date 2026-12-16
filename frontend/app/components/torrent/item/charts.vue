<script setup lang="ts">
import { ref, watch, onMounted, onUnmounted } from 'vue'

interface TimeSpeedPoint {
    time: number
    download: number
    upload: number
}

interface Coord {
    x: number
    y: number
}

const props = withDefaults(
    defineProps<{
        downloadSpeedBps: number
        uploadSpeedBps: number
        timestamp?: number
        windowMs?: number
        tension?: number
    }>(),
    {
        timestamp: 0,
        windowMs: 30_000,
        tension: 0.25,
    },
)

const downloadPath = ref('')
const uploadPath = ref('')

const points: TimeSpeedPoint[] = []
const BASE_MIN_MAX = 10
let animatedMax = BASE_MIN_MAX
let rafId: number | null = null

const initBaseline = () => {
    const now = performance.now()
    points.length = 0
    const stepMs = 1000
    const count = Math.ceil(props.windowMs / stepMs) + 2

    for (let i = count; i >= 1; i--) {
        points.push({
            time: now - i * stepMs,
            download: 0,
            upload: 0,
        })
    }
}

watch(
    () => [props.timestamp, props.downloadSpeedBps, props.uploadSpeedBps] as const,
    ([ts, dlBps, ulBps], [prevTs]) => {
        if (ts !== 0 && ts === prevTs) return

        const now = performance.now()
        const last = points[points.length - 1]
        const pointTime = last && now <= last.time ? last.time + 1 : now

        points.push({
            time: pointTime,
            download: dlBps / 1024,
            upload: ulBps / 1024,
        })

        const cutoff = now - props.windowMs - 4000
        while (points.length > 3 && points[1]!.time < cutoff) {
            points.shift()
        }
    },
)

const buildSmoothPath = (coords: Coord[], tension: number): string => {
    if (coords.length === 0) return ''
    if (coords.length === 1) return `M ${coords[0]!.x.toFixed(2)},${coords[0]!.y.toFixed(2)}`

    let d = `M ${coords[0]!.x.toFixed(2)},${coords[0]!.y.toFixed(2)}`

    for (let i = 0; i < coords.length - 1; i++) {
        const p0 = coords[i === 0 ? i : i - 1]!
        const p1 = coords[i]!
        const p2 = coords[i + 1]!
        const p3 = coords[i + 2 < coords.length ? i + 2 : i + 1]!

        const cp1x = p1.x + ((p2.x - p0.x) / 6) * (tension * 3)
        const cp1y = p1.y + ((p2.y - p0.y) / 6) * (tension * 3)
        const cp2x = p2.x - ((p3.x - p1.x) / 6) * (tension * 3)
        const cp2y = p2.y - ((p3.y - p1.y) / 6) * (tension * 3)

        const clampedCp1y = Math.min(38, Math.max(2, cp1y))
        const clampedCp2y = Math.min(38, Math.max(2, cp2y))

        d += ` C ${cp1x.toFixed(2)},${clampedCp1y.toFixed(2)} ${cp2x.toFixed(2)},${clampedCp2y.toFixed(2)} ${p2.x.toFixed(2)},${p2.y.toFixed(2)}`
    }

    return d
}

const renderFrame = () => {
    const now = performance.now()
    const rightEdgeTime = now - 1500
    const leftEdgeTime = rightEdgeTime - props.windowMs

    let rawMax = 0
    for (const p of points) {
        if (p.time >= leftEdgeTime - 2000) {
            if (p.download > rawMax) rawMax = p.download
            if (p.upload > rawMax) rawMax = p.upload
        }
    }

    const targetMax = Math.max(BASE_MIN_MAX, rawMax * 1.15)

    if (animatedMax <= BASE_MIN_MAX * 1.1 && targetMax > BASE_MIN_MAX * 2) {
        animatedMax = targetMax
    } else {
        animatedMax += (targetMax - animatedMax) * 0.12
    }

    const dlCoords: Coord[] = []
    const ulCoords: Coord[] = []

    for (let i = 0; i < points.length; i++) {
        const p = points[i]!
        const x = ((p.time - leftEdgeTime) / props.windowMs) * 100
        dlCoords.push({ x, y: 38 - (p.download / animatedMax) * 34 })
        ulCoords.push({ x, y: 38 - (p.upload / animatedMax) * 34 })
    }

    downloadPath.value = buildSmoothPath(dlCoords, props.tension)
    uploadPath.value = buildSmoothPath(ulCoords, props.tension)

    rafId = requestAnimationFrame(renderFrame)
}

onMounted(() => {
    initBaseline()
    rafId = requestAnimationFrame(renderFrame)
})

onUnmounted(() => {
    if (rafId !== null) cancelAnimationFrame(rafId)
})
</script>

<template>
    <div class="w-full rounded-md overflow-hidden">
        <svg viewBox="0 0 100 40" preserveAspectRatio="none" class="h-full w-full block relative top-1">
            <path fill="none" stroke="#3b82f6" stroke-width="1.5" vector-effect="non-scaling-stroke"
                stroke-linecap="round" :d="uploadPath" />
            <path fill="none" stroke="#10b981" stroke-width="1.75" vector-effect="non-scaling-stroke"
                stroke-linecap="round" :d="downloadPath" />
        </svg>
    </div>
</template>
