<script setup lang="ts">
import { router, useForm } from '@inertiajs/vue3';
import { Upload } from 'lucide-vue-next';
import { computed, reactive, ref, watch } from 'vue';

import MediaDetails from '@/components/media/MediaDetails.vue';
import MediaTile from '@/components/media/MediaTile.vue';
import Button from '@/components/ui/Button.vue';
import InputError from '@/components/ui/InputError.vue';
import Pagination from '@/components/ui/Pagination.vue';
import SearchInput from '@/components/ui/SearchInput.vue';
import Select from '@/components/ui/Select.vue';
import { admin } from '@/composables/useAdmin';
import { useCan } from '@/composables/useCan';
import { useI18n } from '@/composables/useI18n';
import AppLayout from '@/layouts/AppLayout.vue';
import type { Media, Paginated } from '@/types';

const props = defineProps<{
    media: Paginated<Media>;
    filters: { search: string; type: string };
    accept: string[];
    maxKB: number;
}>();

const { t } = useI18n();
const can = useCan();

const filters = reactive({ search: props.filters.search, type: props.filters.type });
watch(filters, () => {
    const query = Object.fromEntries(Object.entries(filters).filter(([, value]) => value !== ''));
    router.get(admin('/media'), query, { preserveState: true, preserveScroll: true, replace: true });
});

const selectedId = ref<number | null>(null);
const selected = computed(() => props.media.data.find((media) => media.id === selectedId.value) ?? null);

const input = ref<HTMLInputElement>();
const upload = useForm({ files: [] as File[] });
const dragging = ref(false);
const accept = computed(() => props.accept.map((extension) => `.${extension}`).join(','));
const uploadErrors = computed(() =>
    Object.entries(upload.errors as Record<string, string>)
        .filter(([key]) => key.startsWith('files'))
        .map(([, message]) => message),
);

function send(files: FileList | null | undefined) {
    if (!files?.length || !can('media.upload')) return;
    upload.files = Array.from(files);
    upload.post(admin('/media'), {
        forceFormData: true,
        preserveScroll: true,
        onFinish: () => {
            upload.files = [];
            if (input.value) input.value.value = '';
        },
    });
}

function drop(event: DragEvent) {
    dragging.value = false;
    send(event.dataTransfer?.files);
}
</script>

<template>
    <AppLayout :title="t('Media')">
        <template #actions>
            <Button v-if="can('media.upload')" :disabled="upload.processing" @click="input?.click()">
                <Upload class="size-4" aria-hidden="true" />
                {{ upload.processing ? t('Uploading…') : t('Upload files') }}
            </Button>
            <input
                ref="input"
                type="file"
                multiple
                class="sr-only"
                tabindex="-1"
                :accept="accept"
                :aria-label="t('Upload files')"
                @change="send(($event.target as HTMLInputElement).files)"
            />
        </template>

        <div
            class="grid gap-6 lg:grid-cols-[minmax(0,1fr)_20rem]"
            @dragover.prevent="dragging = can('media.upload')"
            @dragleave.self="dragging = false"
            @drop.prevent="drop"
        >
            <div class="grid content-start gap-4">
                <div class="flex flex-wrap items-center gap-3">
                    <SearchInput v-model="filters.search" :placeholder="t('Search by name')" />
                    <div class="w-48">
                        <Select v-model="filters.type" :aria-label="t('Filter by type')">
                            <option value="">{{ t('All types') }}</option>
                            <option value="image">{{ t('Images') }}</option>
                            <option value="document">{{ t('Documents') }}</option>
                            <option value="video">{{ t('Videos') }}</option>
                            <option value="audio">{{ t('Audio') }}</option>
                        </Select>
                    </div>
                </div>

                <p v-if="can('media.upload')" class="text-xs text-muted">
                    {{
                        t('Drop files here, up to 20 at a time and :size MB each.', { size: Math.round(maxKB / 1024) })
                    }}
                </p>
                <InputError v-for="message in uploadErrors" :key="message" :message="message" />

                <div
                    v-if="media.data.length"
                    class="grid grid-cols-2 gap-3 rounded-card sm:grid-cols-3 xl:grid-cols-5"
                    :class="{ 'outline-2 outline-offset-4 outline-accent outline-dashed': dragging }"
                >
                    <MediaTile
                        v-for="item in media.data"
                        :key="item.id"
                        :media="item"
                        :selected="item.id === selectedId"
                        @click="selectedId = item.id === selectedId ? null : item.id"
                    />
                </div>
                <p
                    v-else
                    class="rounded-card border border-dashed border-rule-2 p-12 text-center text-muted"
                    :class="{ 'border-accent': dragging }"
                >
                    {{
                        filters.search || filters.type
                            ? t('No files match these filters.')
                            : t('No files yet. Upload some to use them across the site.')
                    }}
                </p>

                <Pagination :links="media.links" :from="media.from" :to="media.to" :total="media.total" />
            </div>

            <MediaDetails
                v-if="selected"
                :media="selected"
                class="lg:sticky lg:top-20 lg:self-start"
                @close="selectedId = null"
            />
        </div>
    </AppLayout>
</template>
