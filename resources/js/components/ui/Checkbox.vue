<script setup lang="ts">
const model = defineModel<boolean>({ default: false });
</script>

<template>
    <input
        v-model="model"
        type="checkbox"
        class="size-4 rounded border-zinc-300 accent-zinc-900 dark:border-zinc-600 dark:accent-white"
    />
</template>
