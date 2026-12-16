<script setup lang="ts">
import { Window, Events } from '@wailsio/runtime'

const isMaximized = ref(false)
let unlistenResize: (() => void) | null = null

const syncMaximizedState = async () => {
    isMaximized.value = await Window.IsMaximised()
}

const handleMinimize = () => Window.Minimise()
const handleToggleMaximize = () => Window.ToggleMaximise()
const handleClose = () => Window.Close()

onMounted(async () => {
    await syncMaximizedState()
    unlistenResize = Events.On('common:WindowDidResize', () => {
        syncMaximizedState()
    })
})

onUnmounted(() => {
    if (unlistenResize) unlistenResize()
})
</script>

<template>
    <div class="flex items-center h-full"
        :class="isMaximized ? 'p-0' : 'p-1'">
        <button type="button"
            class="h-full w-11 inline-flex items-center justify-center text-muted-foreground hover:bg-accent hover:text-foreground transition-colors"
            tabindex="-1"
            :class="isMaximized ? '' : 'rounded-sm'"
            @click="handleMinimize">
            <Icon name="lucide:minus" mode="svg" class="size-4" />
        </button>

        <button type="button"
            class="h-full w-11 inline-flex items-center justify-center text-muted-foreground hover:bg-accent hover:text-foreground transition-colors"
            tabindex="-1"
            :class="isMaximized ? '' : 'rounded-sm'"
            @click="handleToggleMaximize">
            <Icon :name="isMaximized ? 'lucide:copy' : 'lucide:square'" mode="svg" class="size-3.5" />
        </button>

        <button type="button"
            class="h-full w-11 inline-flex items-center justify-center text-muted-foreground hover:bg-destructive hover:text-destructive-foreground transition-colors"
            tabindex="-1"
            :class="isMaximized ? '' : 'rounded-sm'"
            @click="handleClose">
            <Icon name="lucide:x" mode="svg" class="size-4.5" />
        </button>
    </div>
</template>
