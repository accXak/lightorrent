<script setup lang="ts">
import { useSettingsStore } from '~/store/settings';

const s = useSettingsStore()
</script>

<template>
    <Button variant="ghost" class="rounded-sm"
        @click="s.param.theme = s.param.theme == 'dark' ? 'light' : 'dark'">
        <Icon v-if="s.param.theme == 'dark'" name="mdi:moon-waning-crescent" class="text-base" />
        <Icon v-else name="mdi:white-balance-sunny" class="text-base" />
        {{ s.param.theme == 'dark' ? $t('settings.theme.dark') : $t('settings.theme.light') }}
    </Button>
</template>

<style lang="css" scoped>
</style>