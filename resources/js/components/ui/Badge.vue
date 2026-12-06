<script setup lang="ts">
withDefaults(defineProps<{ tone?: 'neutral' | 'success' | 'warning' | 'danger' | 'info' }>(), { tone: 'neutral' });

const tones = {
    neutral: 'border-rule bg-paper-3 text-ink-2',
    success: 'border-transparent bg-ok-soft text-ok',
    warning: 'border-transparent bg-accent-soft text-ink',
    danger: 'border-transparent bg-bad-soft text-bad',
    info: 'border-transparent bg-cool-soft text-cool',
};
</script>

<template>
    <span
        class="inline-flex h-6 items-center rounded-chip border px-2 text-xs font-medium whitespace-nowrap"
        :class="tones[tone]"
    >
        <slot />
    </span>
</template>
