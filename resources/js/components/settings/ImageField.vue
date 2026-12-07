<script setup lang="ts">
import { ImageOff, Upload } from 'lucide-vue-next';
import { computed, onBeforeUnmount, ref, watch } from 'vue';

import Button from '@/components/ui/Button.vue';
import InputError from '@/components/ui/InputError.vue';
import { useI18n } from '@/composables/useI18n';

const props = defineProps<{
    id: string;
    label: string;
    hint: string;
    accept: string;
    current: string;
    error?: string;
    disabled?: boolean;
    dark?: boolean;
}>();

const file = defineModel<File | null>('file', { required: true });
const removed = defineModel<boolean>('removed', { required: true });

const { t } = useI18n();
const input = ref<HTMLInputElement>();
const preview = ref('');

watch(file, (next) => {
    if (preview.value) URL.revokeObjectURL(preview.value);
    preview.value = next ? URL.createObjectURL(next) : '';
    if (!next && input.value) input.value.value = '';
});
onBeforeUnmount(() => preview.value && URL.revokeObjectURL(preview.value));

const shown = computed(() => preview.value || (removed.value ? '' : props.current));

function pick(event: Event) {
    const chosen = (event.target as HTMLInputElement).files?.[0] ?? null;
    file.value = chosen;
    if (chosen) removed.value = false;
}

function remove() {
    file.value = null;
    removed.value = true;
}
</script>

<template>
    <div class="grid gap-2">
        <span :id="`${id}-label`" class="text-sm font-medium">{{ label }}</span>
        <div class="flex items-center gap-4">
            <div
                class="grid size-20 shrink-0 place-items-center overflow-hidden rounded-card border border-rule"
                :class="dark ? 'bg-neutral-900' : 'bg-paper-2'"
            >
                <img v-if="shown" :src="shown" :alt="label" class="max-h-full max-w-full object-contain p-2" />
                <ImageOff v-else class="size-5 text-muted" aria-hidden="true" />
            </div>
            <div class="grid gap-1.5">
                <div class="flex flex-wrap gap-2">
                    <Button variant="secondary" size="sm" :disabled="disabled" @click="input?.click()">
                        <Upload class="size-4" aria-hidden="true" />
                        {{ shown ? t('Replace') : t('Upload') }}
                    </Button>
                    <Button
                        v-if="shown"
                        variant="ghost"
                        size="sm"
                        class="text-bad"
                        :disabled="disabled"
                        @click="remove"
                    >
                        {{ t('Remove') }}
                    </Button>
                </div>
                <span class="text-xs text-muted">{{ hint }}</span>
            </div>
            <input
                :id="id"
                ref="input"
                type="file"
                class="sr-only"
                tabindex="-1"
                :accept="accept"
                :aria-labelledby="`${id}-label`"
                :disabled="disabled"
                @change="pick"
            />
        </div>
        <InputError :message="error" />
    </div>
</template>
