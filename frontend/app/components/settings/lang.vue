<script setup lang="ts">
import { useSettingsStore } from '~/store/settings'

const s = useSettingsStore()

const isOpen = ref(false)
const { locales, locale, setLocale } = useI18n()

watch(() => locale.value, v => {
    isOpen.value = false
    s.param.locale = v
})
</script>

<template>
    <Popover v-model:open="isOpen">
        <PopoverTrigger as-child>
            <Button variant="ghost"
                class="gap-1.5 text-xs font-medium rounded-sm">
                <Icon name="lucide:globe" mode="svg" class="size-4" />
                <span class="uppercase">{{ locale }}</span>
            </Button>
        </PopoverTrigger>

        <PopoverContent side="left" class="p-1 w-auto bg-window-static">
            <div class="flex flex-col gap-0.5">
                <button v-for="item in locales" :key="item.code" type="button"
                    class="flex items-center justify-start w-full px-4 py-2 gap-1 text-xs rounded-sm transition-colors hover:bg-accent hover:text-accent-foreground"
                    :class="locale === item.code ? 'font-medium text-foreground bg-accent/50' : 'text-muted-foreground'"
                    @click="setLocale(item.code)">
                    <span class="uppercase">{{ item.code }}</span>
                </button>
            </div>
        </PopoverContent>
    </Popover>
</template>
