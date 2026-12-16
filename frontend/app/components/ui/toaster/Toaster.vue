<script lang="ts" setup>
import { Toaster, type ToasterProps } from 'vue-sonner';
import 'vue-sonner/style.css';

const props = defineProps<ToasterProps>();
</script>

<template>
  <Toaster
    class="!z-[60] pointer-events-auto fixed flex flex-col gap-5!"
    data-slot="toaster"
    v-bind="props"
    :toast-options="{
      ...props.toastOptions,
      unstyled: true,
      classes: {
        toast: `p-3 group w-full cursor-default  bg-window-static! text-window-foreground rounded shadow-lg flex items-center gap-2 border! border-border! [&[data-type=default]_[data-content]]:flex [&[data-type=default]_[data-content]]:flex-1
          data-[type=error]:text-red-400!`,
        description: 'group-[&[data-type=default]]:text-muted-foreground ',
        actionButton: 'group-[&[data-type=default]]:px-2 group-[&[data-type=default]]:py-0.5 group-[&[data-type=default]]:rounded group-[&[data-type=default]]:bg-primary group-[&[data-type=default]]:text-primary-foreground group-[&[data-type=default]]:hover:opacity-90',
        cancelButton: 'group-[&[data-type=default]]:px-2 group-[&[data-type=default]]:py-0.5 group-[&[data-type=default]]:rounded group-[&[data-type=default]]:bg-muted group-[&[data-type=default]]:text-muted-foreground group-[&[data-type=default]]:hover:opacity-90',
      },
    }"
  />
</template>
