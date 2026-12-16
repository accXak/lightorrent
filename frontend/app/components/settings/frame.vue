<script setup lang="ts">
import { useSettingsStore } from '~/store/settings';

const s = useSettingsStore()
</script>

<template>
    <Button variant="ghost" class="rounded-sm" :class="s.param.frame ? '' : 'text-primary/50 hover:text-primary/70'"
        @click="s.param.frame = !s.param.frame">
        <Icon name="mdi:application-outline" class="text-base" />
        {{ $t('settings.frame') }}
    </Button>
</template>

<style lang="css" scoped>
</style>