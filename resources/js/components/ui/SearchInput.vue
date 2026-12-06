<script setup lang="ts">
import { Search } from 'lucide-vue-next';
import { onBeforeUnmount, ref, watch } from 'vue';

const props = withDefaults(defineProps<{ modelValue?: string | null; placeholder?: string }>(), {
    modelValue: '',
    placeholder: 'Search…',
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
            class="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-zinc-400"
            aria-hidden="true"
        />
        <input
            v-model="value"
            type="search"
            :placeholder="placeholder"
            class="h-10 w-full rounded-md border border-zinc-300 bg-white pr-3 pl-9 text-sm outline-none focus:border-zinc-500 focus:ring-2 focus:ring-zinc-500/20 dark:border-zinc-700 dark:bg-zinc-900"
        />
    </label>
</template>
