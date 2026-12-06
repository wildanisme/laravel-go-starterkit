<script setup lang="ts">
defineProps<{ invalid?: boolean }>();

const model = defineModel<string | number | null>();
</script>

<template>
    <input
        v-model="model"
        :aria-invalid="invalid || undefined"
        class="block h-10 w-full rounded-md border border-zinc-300 bg-white px-3 text-sm text-zinc-900 shadow-xs outline-none placeholder:text-zinc-400 focus:border-zinc-500 focus:ring-2 focus:ring-zinc-500/20 aria-invalid:border-red-500 disabled:opacity-60 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
    />
</template>
