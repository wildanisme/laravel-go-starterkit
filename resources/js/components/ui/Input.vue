<script setup lang="ts">
defineProps<{ invalid?: boolean }>();

const model = defineModel<string | number | null>();
</script>

<template>
    <input
        v-model="model"
        :aria-invalid="invalid || undefined"
        class="block h-10 w-full rounded-pill border border-rule-2 bg-paper-3 px-3 text-md text-ink outline-none placeholder:text-muted hover:border-muted focus-visible:outline-2 focus-visible:-outline-offset-1 focus-visible:outline-focus disabled:cursor-not-allowed disabled:opacity-55 aria-invalid:border-bad sm:text-sm"
    />
</template>
