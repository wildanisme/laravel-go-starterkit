<script setup lang="ts">
import { useBrand } from '@/composables/useBrand';
import { Head, Link, usePage } from '@inertiajs/vue3';
import { computed } from 'vue';

import AppLogo from '@/components/AppLogo.vue';
import PublicLanguages from '@/components/public/PublicLanguages.vue';
import PublicNav from '@/components/public/PublicNav.vue';
import { useI18n } from '@/composables/useI18n';
import { usePublicUrl } from '@/composables/usePublicUrl';
import type { PublicProps, SharedProps } from '@/types';

defineProps<{ title?: string }>();

const { t } = useI18n();
const url = usePublicUrl();
const page = usePage<SharedProps & PublicProps>();
const site = computed(() => page.props.site);
const description = computed(() => page.props.public?.description ?? '');
const contact = computed(() => page.props.public?.contact);
const social = computed(() => page.props.public?.social ?? []);
const year = new Date().getFullYear();

const networks: Record<string, string> = {
    facebook: 'Facebook',
    instagram: 'Instagram',
    x: 'X',
    youtube: 'YouTube',
    tiktok: 'TikTok',
    linkedin: 'LinkedIn',
    whatsapp: 'WhatsApp',
};

const link =
    'rounded-chip underline decoration-rule-2 underline-offset-4 transition-colors duration-(--dur-micro) hover:text-ink hover:decoration-muted focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus';

const brandTheme = useBrand();
</script>

<template>
    <Head v-if="title" :title="title" />
    <div class="flex min-h-screen flex-col bg-paper text-ink" :class="brandTheme.class" :style="brandTheme.style">
        <a
            href="#content"
            class="sr-only rounded-chip bg-accent px-3 py-2 text-accent-ink focus:not-sr-only focus:absolute focus:top-3 focus:left-3 focus:z-50"
        >
            {{ t('Skip to content') }}
        </a>

        <header class="border-b border-rule">
            <div class="mx-auto flex h-16 w-full max-w-6xl items-center gap-6 px-4 sm:px-6">
                <Link
                    :href="url('/')"
                    class="flex max-w-[60%] min-w-0 rounded-chip focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-focus"
                >
                    <AppLogo />
                </Link>
                <div class="ml-auto flex items-center gap-2">
                    <PublicNav />
                    <PublicLanguages />
                </div>
            </div>
        </header>

        <main id="content" class="flex-1">
            <slot />
        </main>

        <footer class="border-t border-rule bg-paper-2 text-sm text-muted">
            <div class="mx-auto grid w-full max-w-6xl gap-8 px-4 py-12 sm:grid-cols-3 sm:px-6">
                <div class="grid content-start gap-2">
                    <p class="font-medium text-ink">{{ site.name }}</p>
                    <p v-if="site.tagline">{{ site.tagline }}</p>
                    <p v-if="description" class="max-w-prose">{{ description }}</p>
                </div>

                <address
                    v-if="contact && (contact.email || contact.phone || contact.address)"
                    class="grid content-start gap-2 not-italic"
                >
                    <p class="font-medium text-ink">{{ t('Contact') }}</p>
                    <p v-if="contact.address" class="whitespace-pre-line">{{ contact.address }}</p>
                    <a
                        v-if="contact.phone"
                        :href="`tel:${contact.phone.replace(/\s+/g, '')}`"
                        :class="link"
                        class="justify-self-start"
                    >
                        {{ contact.phone }}
                    </a>
                    <a v-if="contact.email" :href="`mailto:${contact.email}`" :class="link" class="justify-self-start">
                        {{ contact.email }}
                    </a>
                </address>

                <div v-if="social.length" class="grid content-start gap-2">
                    <p class="font-medium text-ink">{{ t('Follow us') }}</p>
                    <ul class="grid gap-2">
                        <li v-for="account in social" :key="account.network">
                            <a :href="account.url" target="_blank" rel="noopener me" :class="link">
                                {{ networks[account.network] ?? account.network }}
                            </a>
                        </li>
                    </ul>
                </div>
            </div>
            <div class="border-t border-rule">
                <p class="mx-auto w-full max-w-6xl px-4 py-4 text-xs sm:px-6">
                    {{ t('© :year :name', { year, name: site.name }) }}
                </p>
            </div>
        </footer>
    </div>
</template>
