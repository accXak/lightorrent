<script setup lang="ts">
</script>

<template>
    <div class="h-12 w-full flex items-center pl-3 justify-between select-none shrink-0 [--wails-draggable:drag]">
        <div class="flex items-center gap-2 pointer-events-none opacity-70">
            <Icon name="lucide:zap" class="size-4 text-primary" />
            <span class="text-sm tracking-wide text-foreground">
                Lightorrent
            </span>
        </div>

        <div class="grow h-full [--wails-draggable:drag]" />

        <WindowToolbar class="[--wails-draggable:no-drag] mx-2 md:mx-5" />

        <div class="grow h-full [--wails-draggable:drag]" />
        
        <div class="[--wails-draggable:no-drag] h-full flex py-1">
            <WindowPanelSettings />
        </div>

        <WindowButtons class="[--wails-draggable:no-drag]" />
    </div>
</template>
