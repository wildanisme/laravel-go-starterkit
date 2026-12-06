<script setup lang="ts">
const model = defineModel<boolean>({ default: false });
</script>

<template>
    <input
        v-model="model"
        type="checkbox"
        class="size-4 shrink-0 cursor-pointer accent-accent focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus disabled:cursor-not-allowed disabled:opacity-55"
    />
</template>
