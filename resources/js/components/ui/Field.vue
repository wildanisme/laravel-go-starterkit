<script setup lang="ts">
import InputError from './InputError.vue';
import Label from './Label.vue';

defineProps<{ label: string; for: string; error?: string }>();
</script>

<template>
    <div class="grid gap-1.5">
        <div class="flex items-baseline justify-between gap-3">
            <Label :for="$props.for">{{ label }}</Label>
            <slot name="hint" />
        </div>
        <slot />
        <InputError :message="error" />
    </div>
</template>
