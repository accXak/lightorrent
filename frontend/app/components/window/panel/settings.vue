<script setup lang="ts">
function about () {
    useNuxtApp().callHook('about:show')
}
</script>

<template>
    <Popover>
        <PopoverTrigger>
            <Button variant="ghost" class="p-3 h-full text-window-foreground/50"><Icon name="lucide:settings" class="text-xl" /></Button>
        </PopoverTrigger>
        <PopoverContent class="mt-1 bg-window-static p-1 flex flex-col gap-1 min-w-40 w-auto">
            <div class="flex flex-col gap-1">
                <SettingsTheme class="w-full justify-start" />
                <SettingsFrame class="w-full justify-start" />
                <div class="border-t w-full pt-1 flex justify-end">
                    <SettingsLang />
                    <div class="grow"></div>
                    <Button variant="ghost" class="text-xl px-3 rounded-sm" @click="about"><Icon name="lucide:heart" /></Button>
                </div>
            </div>
        </PopoverContent>
    </Popover>
</template>

<style lang="css" scoped>
</style>