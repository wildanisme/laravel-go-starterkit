<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import { computed } from 'vue';

const props = withDefaults(
    defineProps<{
        variant?: 'primary' | 'secondary' | 'danger' | 'ghost';
        size?: 'sm' | 'md';
        type?: 'button' | 'submit';
        href?: string;
        // download links to a file, which Inertia can't visit.
        download?: boolean;
        disabled?: boolean;
    }>(),
    { variant: 'primary', size: 'md', type: 'button', href: undefined, download: false, disabled: false },
);

const variants = {
    primary: 'bg-accent text-accent-ink hover:bg-accent/88 active:bg-accent/80',
    secondary: 'border border-rule-2 bg-paper-2 text-ink hover:bg-paper-3 active:bg-rule',
    danger: 'bg-bad text-accent-ink hover:bg-bad/88 active:bg-bad/80',
    ghost: 'text-ink-2 hover:bg-paper-3 hover:text-ink active:bg-rule',
};

const sizes = { sm: 'h-8 px-3 text-sm', md: 'h-10 px-4 text-sm' };

const classes = computed(() => [
    'inline-flex shrink-0 items-center justify-center gap-2 rounded-pill font-medium whitespace-nowrap transition-colors duration-(--dur-micro) focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus disabled:cursor-not-allowed disabled:opacity-55 aria-disabled:cursor-not-allowed aria-disabled:opacity-55',
    variants[props.variant],
    sizes[props.size],
]);
</script>

<template>
    <a v-if="href && download" :href="href" download :class="classes"><slot /></a>
    <Link v-else-if="href" :href="href" :class="classes"><slot /></Link>
    <button v-else :type="type" :disabled="disabled" :class="classes"><slot /></button>
</template>
