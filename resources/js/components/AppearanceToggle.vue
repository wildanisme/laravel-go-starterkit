<script setup lang="ts">
import { Monitor, Moon, Sun } from 'lucide-vue-next';
import { computed } from 'vue';

import { type Appearance, useAppearance } from '@/composables/useAppearance';
import { useI18n } from '@/composables/useI18n';

const { t } = useI18n();

const { appearance, set } = useAppearance();
const choices = computed<{ value: Appearance; label: string; icon: typeof Sun }[]>(() => [
    { value: 'light', label: t('Light'), icon: Sun },
    { value: 'dark', label: t('Dark'), icon: Moon },
    { value: 'system', label: t('System'), icon: Monitor },
]);
</script>

<template>
    <div
        role="radiogroup"
        :aria-label="t('Theme')"
        class="inline-flex gap-0.5 rounded-pill border border-rule bg-paper-3 p-0.5"
    >
        <button
            v-for="choice in choices"
            :key="choice.value"
            type="button"
            role="radio"
            :aria-checked="appearance === choice.value"
            class="flex h-7 items-center gap-1.5 rounded-chip px-2.5 text-xs font-medium transition-colors duration-(--dur-micro) focus-visible:outline-2 focus-visible:outline-focus"
            :class="
                appearance === choice.value
                    ? 'border border-rule-2 bg-paper-2 text-ink'
                    : 'border border-transparent text-muted hover:text-ink'
            "
            @click="set(choice.value)"
        >
            <component :is="choice.icon" class="size-3.5" aria-hidden="true" />
            {{ choice.label }}
        </button>
    </div>
</template>
