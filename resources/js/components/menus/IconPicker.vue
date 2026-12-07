<script setup lang="ts">
import { Check, ChevronDown } from 'lucide-vue-next';
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue';

import NavIcon, { navIcons } from '@/components/NavIcon.vue';
import { useI18n } from '@/composables/useI18n';

const { t } = useI18n();

const props = defineProps<{ id: string; invalid?: boolean }>();
const model = defineModel<string>({ default: '' });

const options = computed(() => ['', ...Object.keys(navIcons)]);
const open = ref(false);
const active = ref(0);
const root = ref<HTMLElement | null>(null);
const list = ref<HTMLElement | null>(null);
const listId = computed(() => `${props.id}-listbox`);

function optionId(index: number): string {
    return `${props.id}-option-${index}`;
}

function label(name: string): string {
    return name || t('None');
}

async function show() {
    active.value = Math.max(0, options.value.indexOf(model.value));
    open.value = true;
    await nextTick();
    list.value?.focus();
    scrollActive();
}

function hide(refocus = true) {
    open.value = false;
    if (refocus) root.value?.querySelector('button')?.focus();
}

function choose(index: number) {
    model.value = options.value[index];
    hide();
}

function scrollActive() {
    document.getElementById(optionId(active.value))?.scrollIntoView({ block: 'nearest' });
}

function move(to: number) {
    active.value = Math.min(options.value.length - 1, Math.max(0, to));
    scrollActive();
}

function onButtonKey(event: KeyboardEvent) {
    if (['ArrowDown', 'ArrowUp', 'Enter', ' '].includes(event.key)) {
        event.preventDefault();
        show();
    }
}

function onListKey(event: KeyboardEvent) {
    const keys: Record<string, () => void> = {
        ArrowDown: () => move(active.value + 1),
        ArrowUp: () => move(active.value - 1),
        Home: () => move(0),
        End: () => move(options.value.length - 1),
        Enter: () => choose(active.value),
        ' ': () => choose(active.value),
        Escape: () => hide(),
    };

    if (event.key === 'Tab') return hide(false);
    if (keys[event.key]) {
        event.preventDefault();
        return keys[event.key]();
    }
    if (event.key.length === 1) {
        const letter = event.key.toLowerCase();
        const start = active.value + 1;
        const order = [...options.value.slice(start), ...options.value.slice(0, start)];
        const match = order.find((name) => name.toLowerCase().startsWith(letter));
        if (match !== undefined) move(options.value.indexOf(match));
    }
}

function onOutside(event: Event) {
    if (open.value && root.value && !root.value.contains(event.target as Node)) hide(false);
}

onMounted(() => document.addEventListener('click', onOutside));
onBeforeUnmount(() => document.removeEventListener('click', onOutside));
</script>

<template>
    <div ref="root" class="relative">
        <button
            :id="id"
            type="button"
            aria-haspopup="listbox"
            :aria-expanded="open"
            :aria-controls="listId"
            :aria-invalid="invalid || undefined"
            class="flex h-10 w-full items-center gap-2.5 rounded-pill border border-rule-2 bg-paper-3 px-3 text-left text-md text-ink outline-none hover:border-muted focus-visible:outline-2 focus-visible:-outline-offset-1 focus-visible:outline-focus aria-invalid:border-bad sm:text-sm"
            @click="open ? hide() : show()"
            @keydown="onButtonKey"
        >
            <NavIcon v-if="model" :name="model" class="text-ink-2" />
            <span class="min-w-0 flex-1 truncate" :class="model ? '' : 'text-muted'">{{ label(model) }}</span>
            <ChevronDown class="size-4 shrink-0 text-muted" aria-hidden="true" />
        </button>

        <ul
            v-show="open"
            :id="listId"
            ref="list"
            role="listbox"
            tabindex="-1"
            :aria-labelledby="id"
            :aria-activedescendant="open ? optionId(active) : undefined"
            class="absolute inset-x-0 z-(--z-dropdown) mt-1 max-h-72 overflow-y-auto rounded-card border border-rule-2 bg-paper-2 p-1 outline-none"
            @keydown="onListKey"
        >
            <li
                v-for="(name, index) in options"
                :id="optionId(index)"
                :key="name || 'none'"
                role="option"
                :aria-selected="model === name"
                class="flex h-9 cursor-pointer items-center gap-2.5 rounded-pill px-2.5 text-sm"
                :class="index === active ? 'bg-paper-3 text-ink' : 'text-ink-2'"
                @mousemove="active = index"
                @click="choose(index)"
            >
                <NavIcon v-if="name" :name="name" :class="model === name ? 'text-accent' : 'text-muted'" />
                <span v-else class="size-4 shrink-0" aria-hidden="true" />
                <span class="min-w-0 flex-1 truncate" :class="name ? '' : 'text-muted'">{{ label(name) }}</span>
                <Check v-if="model === name" class="size-4 shrink-0 text-accent" aria-hidden="true" />
            </li>
        </ul>
    </div>
</template>
