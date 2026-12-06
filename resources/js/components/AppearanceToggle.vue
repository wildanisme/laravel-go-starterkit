<script setup lang="ts">
import { Monitor, Moon, Sun } from 'lucide-vue-next';
import { type Appearance, useAppearance } from '@/composables/useAppearance';

const { appearance, set } = useAppearance();
const choices: { value: Appearance; label: string; icon: typeof Sun }[] = [
    { value: 'light', label: 'Light', icon: Sun },
    { value: 'dark', label: 'Dark', icon: Moon },
    { value: 'system', label: 'System', icon: Monitor },
];
</script>

<template>
    <div role="radiogroup" aria-label="Theme" class="inline-flex gap-1 rounded-lg bg-zinc-100 p-1 dark:bg-zinc-800">
        <button
            v-for="choice in choices"
            :key="choice.value"
            type="button"
            role="radio"
            :aria-checked="appearance === choice.value"
            :title="choice.label"
            class="flex items-center gap-1.5 rounded-md px-2.5 py-1 text-xs font-medium"
            :class="
                appearance === choice.value
                    ? 'bg-white text-zinc-900 shadow-sm dark:bg-zinc-700 dark:text-white'
                    : 'text-zinc-500 hover:text-zinc-900 dark:text-zinc-400 dark:hover:text-white'
            "
            @click="set(choice.value)"
        >
            <component :is="choice.icon" class="size-3.5" aria-hidden="true" />
            {{ choice.label }}
        </button>
    </div>
</template>
