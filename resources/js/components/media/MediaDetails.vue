<script setup lang="ts">
import { router, useForm, usePage } from '@inertiajs/vue3';
import { Check, Copy, ExternalLink, Trash2, X } from 'lucide-vue-next';
import { ref, watch } from 'vue';

import Button from '@/components/ui/Button.vue';
import ConfirmDialog from '@/components/ui/ConfirmDialog.vue';
import Field from '@/components/ui/Field.vue';
import Input from '@/components/ui/Input.vue';
import TranslationFields from '@/components/ui/TranslationFields.vue';
import { admin } from '@/composables/useAdmin';
import { useCan } from '@/composables/useCan';
import { formatBytes, formatDateTime } from '@/composables/useFormat';
import { useI18n } from '@/composables/useI18n';
import { useToasts } from '@/composables/useToasts';
import type { Media, SharedProps } from '@/types';

const props = defineProps<{ media: Media }>();
const emit = defineEmits<{ close: [] }>();

const { t } = useI18n();
const can = useCan();
const { push } = useToasts();
const locale = usePage<SharedProps>().props.locale;

const form = useForm({ alt: '', alt_translations: {} as Record<string, string> });
watch(
    () => props.media,
    (media) => {
        form.defaults({ alt: media.alt, alt_translations: { ...media.alt_translations } });
        form.reset();
        form.clearErrors();
    },
    { immediate: true },
);

const copied = ref(false);
async function copy() {
    await navigator.clipboard.writeText(props.media.link);
    copied.value = true;
    setTimeout(() => (copied.value = false), 2000);
}

const confirming = ref(false);
const deleting = ref(false);
function destroy() {
    router.delete(admin(`/media/${props.media.id}`), {
        preserveScroll: true,
        onStart: () => (deleting.value = true),
        onFinish: () => {
            deleting.value = false;
            confirming.value = false;
        },
        onSuccess: () => emit('close'),
        onError: (errors) => push(Object.values(errors)[0] ?? t('Something went wrong.'), 'error'),
    });
}
</script>

<template>
    <aside :aria-label="t('File details')" class="grid content-start gap-4 rounded-card border border-rule p-4">
        <div class="flex items-start justify-between gap-2">
            <h2 class="min-w-0 text-base break-words">{{ media.name }}</h2>
            <Button variant="ghost" size="sm" :aria-label="t('Close')" @click="emit('close')">
                <X class="size-4" aria-hidden="true" />
            </Button>
        </div>

        <img
            v-if="media.mime_type.startsWith('image/')"
            :src="media.url"
            :alt="media.alt"
            class="max-h-64 w-full rounded-chip bg-paper-3 object-contain"
        />

        <dl class="grid grid-cols-[auto_minmax(0,1fr)] gap-x-4 gap-y-1 text-sm">
            <dt class="text-muted">{{ t('Type') }}</dt>
            <dd class="measured truncate text-xs">{{ media.mime_type }}</dd>
            <dt class="text-muted">{{ t('Size') }}</dt>
            <dd>{{ formatBytes(media.size, locale) }}</dd>
            <template v-if="media.width && media.height">
                <dt class="text-muted">{{ t('Dimensions') }}</dt>
                <dd>{{ t(':width × :height pixels', { width: media.width, height: media.height }) }}</dd>
            </template>
            <dt class="text-muted">{{ t('Stored on') }}</dt>
            <dd>{{ media.disk === 's3' ? t('Bucket') : t('This server') }}</dd>
            <dt class="text-muted">{{ t('Uploaded') }}</dt>
            <dd>
                {{ formatDateTime(media.created_at, locale) }}
                <span v-if="media.creator" class="text-muted">· {{ media.creator.name }}</span>
            </dd>
        </dl>

        <div class="flex flex-wrap gap-2">
            <Button variant="secondary" size="sm" @click="copy">
                <component :is="copied ? Check : Copy" class="size-4" aria-hidden="true" />
                {{ copied ? t('Copied') : t('Copy URL') }}
            </Button>
            <a
                :href="media.link"
                target="_blank"
                rel="noopener"
                class="inline-flex items-center gap-1.5 rounded-chip px-2.5 py-1.5 text-sm text-muted transition-colors duration-(--dur-micro) hover:text-ink focus-visible:outline-2 focus-visible:outline-focus"
            >
                <ExternalLink class="size-4" aria-hidden="true" />
                {{ t('Open') }}
            </a>
        </div>

        <form
            v-if="media.mime_type.startsWith('image/')"
            class="grid gap-3 border-t border-rule pt-4"
            @submit.prevent="form.put(admin(`/media/${media.id}`), { preserveScroll: true })"
        >
            <fieldset :disabled="!can('media.update')" class="grid gap-3">
                <Field :label="t('Alternative text')" for="alt" :error="form.errors.alt">
                    <Input id="alt" v-model="form.alt" maxlength="300" :invalid="!!form.errors.alt" />
                    <template #hint>
                        <span class="text-xs text-muted">{{
                            t('What the image shows, for people who can’t see it')
                        }}</span>
                    </template>
                </Field>
                <TranslationFields
                    id="alt_translations"
                    v-model="form.alt_translations"
                    field="alt_translations"
                    :label="t('Alternative text')"
                    :errors="form.errors as Record<string, string | undefined>"
                    :maxlength="300"
                />
            </fieldset>
            <div v-if="can('media.update')">
                <Button type="submit" size="sm" :disabled="form.processing || !form.isDirty">{{ t('Save') }}</Button>
            </div>
        </form>

        <div v-if="can('media.delete')" class="border-t border-rule pt-4">
            <Button variant="ghost" size="sm" class="text-bad" @click="confirming = true">
                <Trash2 class="size-4" aria-hidden="true" />
                {{ t('Delete file') }}
            </Button>
        </div>

        <ConfirmDialog
            :open="confirming"
            :title="t('Delete file?')"
            :description="
                t(
                    ':name will be deleted from the library and its storage. Pages that link to it will show it missing. This cannot be undone.',
                    {
                        name: media.name,
                    },
                )
            "
            :confirm-label="t('Delete file')"
            :processing="deleting"
            @confirm="destroy"
            @cancel="confirming = false"
        />
    </aside>
</template>
