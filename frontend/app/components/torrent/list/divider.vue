<script setup lang="ts">
const props = defineProps<{ title?:string }>()
</script>

<template>
    <div class="col-span-full flex items-center gap-2 p-1.5 py-2 opacity-50">
        <div class="border-b border-foreground/40 grow"></div>
        <div class="uppercase text-xs"><slot />{{ title }}</div>
    </div>
</template>

<style lang="css" scoped>
</style>