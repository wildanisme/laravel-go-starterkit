<script setup lang="ts">
import { Search } from 'lucide-vue-next';
import { onBeforeUnmount, ref, watch } from 'vue';
import { useI18n } from '@/composables/useI18n';

const { t } = useI18n();

const props = withDefaults(defineProps<{ modelValue?: string | null; placeholder?: string }>(), {
    modelValue: '',
    placeholder: undefined,
});
const emit = defineEmits<{ 'update:modelValue': [value: string] }>();

const value = ref(props.modelValue ?? '');
let timer: ReturnType<typeof setTimeout> | undefined;

watch(value, (next) => {
    clearTimeout(timer);
    timer = setTimeout(() => emit('update:modelValue', next), 300);
});

onBeforeUnmount(() => clearTimeout(timer));
</script>

<template>
    <label class="relative block w-full sm:w-72">
        <span class="sr-only">{{ placeholder }}</span>
        <Search
            class="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted"
            aria-hidden="true"
        />
        <input
            v-model="value"
            type="search"
            name="search"
            autocomplete="off"
            :placeholder="placeholder ?? t('Search…')"
            class="h-10 w-full rounded-pill border border-rule-2 bg-paper-3 pr-3 pl-9 text-md text-ink outline-none placeholder:text-muted hover:border-muted focus-visible:outline-2 focus-visible:-outline-offset-1 focus-visible:outline-focus sm:text-sm"
        />
    </label>
</template>
