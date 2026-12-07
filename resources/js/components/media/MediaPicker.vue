<script setup lang="ts">
import { useForm } from '@inertiajs/vue3';
import { ImageOff, Library, Upload, X } from 'lucide-vue-next';
import { nextTick, ref, watch } from 'vue';

import MediaTile from '@/components/media/MediaTile.vue';
import Button from '@/components/ui/Button.vue';
import InputError from '@/components/ui/InputError.vue';
import SearchInput from '@/components/ui/SearchInput.vue';
import { admin } from '@/composables/useAdmin';
import { useCan } from '@/composables/useCan';
import { useI18n } from '@/composables/useI18n';
import type { Media } from '@/types';

// MediaChoice is a picked file, as a form keeps it.
export interface MediaChoice {
    id: number;
    name: string;
    url: string;
}

const props = defineProps<{
    id: string;
    label: string;
    hint?: string;
    error?: string;
    disabled?: boolean;
    dark?: boolean;
    // accept narrows the files offered, by their type: image/png, image/*.
    accept?: string[];
}>();

const model = defineModel<MediaChoice | null>({ required: true });

const { t } = useI18n();
const can = useCan();

const dialog = ref<HTMLDialogElement>();
const files = ref<Media[]>([]);
const page = ref(1);
const hasMore = ref(false);
const loading = ref(false);
const failed = ref(false);
const search = ref('');

const fits = (media: Media) =>
    !props.accept ||
    props.accept.some((type) =>
        type.endsWith('/*') ? media.mime_type.startsWith(type.slice(0, -1)) : media.mime_type === type,
    );

async function load(reset = false) {
    if (reset) {
        page.value = 1;
        files.value = [];
    }
    loading.value = true;
    failed.value = false;
    const query = new URLSearchParams({ page: String(page.value), type: 'image' });
    if (search.value) query.set('search', search.value);
    try {
        const response = await fetch(admin(`/media-choices?${query}`), { headers: { Accept: 'application/json' } });
        if (!response.ok) throw new Error(String(response.status));
        const body = (await response.json()) as { data: Media[]; has_more: boolean };
        files.value = [...files.value, ...body.data];
        hasMore.value = body.has_more;
    } catch {
        failed.value = true;
    } finally {
        loading.value = false;
    }
}

function more() {
    page.value++;
    void load();
}

watch(search, () => void load(true));

async function open() {
    dialog.value?.showModal();
    await nextTick();
    void load(true);
}

function pick(media: Media) {
    if (!fits(media)) return;
    model.value = { id: media.id, name: media.name, url: media.url };
    dialog.value?.close();
}

const input = ref<HTMLInputElement>();
const upload = useForm({ files: [] as File[] });
function send(chosen: FileList | null) {
    if (!chosen?.length) return;
    upload.files = Array.from(chosen);
    upload.post(admin('/media'), {
        forceFormData: true,
        preserveState: true,
        preserveScroll: true,
        onSuccess: () => void load(true),
        onFinish: () => {
            upload.files = [];
            if (input.value) input.value.value = '';
        },
    });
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
                <img v-if="model" :src="model.url" :alt="label" class="max-h-full max-w-full object-contain p-2" />
                <ImageOff v-else class="size-5 text-muted" aria-hidden="true" />
            </div>
            <div class="grid gap-1.5">
                <div class="flex flex-wrap gap-2">
                    <Button
                        :id="id"
                        variant="secondary"
                        size="sm"
                        :disabled="disabled || !can('media.view')"
                        :aria-describedby="`${id}-label`"
                        @click="open"
                    >
                        <Library class="size-4" aria-hidden="true" />
                        {{ model ? t('Change') : t('Choose from library') }}
                    </Button>
                    <Button
                        v-if="model"
                        variant="ghost"
                        size="sm"
                        class="text-bad"
                        :disabled="disabled"
                        @click="model = null"
                    >
                        {{ t('Remove') }}
                    </Button>
                </div>
                <span v-if="hint" class="text-xs text-muted">{{ hint }}</span>
            </div>
        </div>
        <InputError :message="error" />

        <dialog
            ref="dialog"
            :aria-label="label"
            class="m-auto w-[min(56rem,calc(100vw-2rem))] rounded-card border border-rule bg-paper p-0 text-ink backdrop:bg-ink/40"
        >
            <div class="grid max-h-[85vh] grid-rows-[auto_minmax(0,1fr)_auto] gap-4 p-5">
                <div class="flex flex-wrap items-center gap-3">
                    <h2 class="mr-auto text-lg">{{ t('Choose :name', { name: label }) }}</h2>
                    <Button
                        v-if="can('media.upload')"
                        variant="secondary"
                        size="sm"
                        :disabled="upload.processing"
                        @click="input?.click()"
                    >
                        <Upload class="size-4" aria-hidden="true" />
                        {{ upload.processing ? t('Uploading…') : t('Upload files') }}
                    </Button>
                    <input
                        ref="input"
                        type="file"
                        multiple
                        accept="image/*,.ico"
                        class="sr-only"
                        tabindex="-1"
                        :aria-label="t('Upload files')"
                        @change="send(($event.target as HTMLInputElement).files)"
                    />
                    <Button variant="ghost" size="sm" :aria-label="t('Close')" @click="dialog?.close()">
                        <X class="size-4" aria-hidden="true" />
                    </Button>
                </div>

                <div class="grid content-start gap-3 overflow-y-auto">
                    <SearchInput v-model="search" :placeholder="t('Search by name')" />
                    <InputError
                        v-for="message in Object.values(upload.errors as Record<string, string>)"
                        :key="message"
                        :message="message"
                    />
                    <p v-if="failed" class="text-sm text-bad">{{ t('The library couldn’t be loaded. Try again.') }}</p>
                    <div v-if="files.length" class="grid grid-cols-3 gap-3 sm:grid-cols-4 md:grid-cols-6">
                        <MediaTile
                            v-for="file in files"
                            :key="file.id"
                            :media="file"
                            :selected="model?.id === file.id"
                            :disabled="!fits(file)"
                            :class="{ 'opacity-40': !fits(file) }"
                            :title="fits(file) ? file.name : t('This kind of file can’t be used here')"
                            @click="pick(file)"
                        />
                    </div>
                    <p v-else-if="!loading && !failed" class="p-8 text-center text-muted">
                        {{
                            search ? t('No files match these filters.') : t('No images yet. Upload one to use it here.')
                        }}
                    </p>
                    <div v-if="hasMore" class="flex justify-center">
                        <Button variant="secondary" size="sm" :disabled="loading" @click="more">{{
                            t('Load more')
                        }}</Button>
                    </div>
                </div>

                <p class="text-xs text-muted">{{ t('Pick a file to use it.') }}</p>
            </div>
        </dialog>
    </div>
</template>
