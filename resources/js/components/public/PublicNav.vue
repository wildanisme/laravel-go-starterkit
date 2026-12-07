<script setup lang="ts">
import { Link, usePage } from '@inertiajs/vue3';
import { ChevronDown, Menu } from 'lucide-vue-next';
import { computed } from 'vue';

import { useI18n } from '@/composables/useI18n';
import type { PublicLink, PublicProps, SharedProps } from '@/types';

const { t } = useI18n();
const page = usePage<SharedProps & PublicProps>();
const menu = computed(() => page.props.public?.menu ?? []);
// A parent's own page leads the list of the pages under it.
const withParent = (link: PublicLink): PublicLink[] => [{ ...link, children: [] }, ...link.children];
const current = (link: PublicLink) => !link.external && page.url.split('?')[0] === link.url;

const item =
    'flex items-center gap-1 rounded-chip px-3 py-2 text-muted transition-colors duration-(--dur-micro) hover:text-ink focus-visible:outline-2 focus-visible:outline-focus aria-[current=page]:font-medium aria-[current=page]:text-ink';
</script>

<template>
    <details v-if="menu.length" class="group/nav relative md:contents">
        <summary
            class="flex cursor-pointer list-none items-center gap-2 rounded-chip px-3 py-2 text-sm focus-visible:outline-2 focus-visible:outline-focus md:hidden"
        >
            <Menu class="size-4" aria-hidden="true" />
            {{ t('Menu') }}
        </summary>
        <nav
            :aria-label="t('Main')"
            class="absolute right-0 z-30 mt-2 w-64 rounded-card border border-rule bg-paper-2 p-2 shadow-lg md:static md:mt-0 md:w-auto md:border-0 md:bg-transparent md:p-0 md:shadow-none"
        >
            <ul class="grid gap-1 text-sm md:flex md:items-center">
                <li v-for="link in menu" :key="link.url + link.label" class="relative">
                    <details v-if="link.children.length" class="group/sub">
                        <summary :class="item" class="cursor-pointer list-none">
                            {{ link.label }}
                            <ChevronDown
                                class="size-4 transition-transform duration-(--dur-micro) group-open/sub:rotate-180"
                                aria-hidden="true"
                            />
                        </summary>
                        <ul
                            class="grid gap-1 pl-3 md:absolute md:top-full md:left-0 md:z-30 md:mt-1 md:w-56 md:rounded-card md:border md:border-rule md:bg-paper-2 md:p-2 md:pl-2 md:shadow-lg"
                        >
                            <li v-for="child in withParent(link)" :key="child.url + child.label">
                                <a v-if="child.external" :href="child.url" target="_blank" rel="noopener" :class="item">
                                    {{ child.label }}
                                </a>
                                <Link
                                    v-else
                                    :href="child.url"
                                    :class="item"
                                    :aria-current="current(child) ? 'page' : undefined"
                                >
                                    {{ child.label }}
                                </Link>
                            </li>
                        </ul>
                    </details>
                    <a v-else-if="link.external" :href="link.url" target="_blank" rel="noopener" :class="item">
                        {{ link.label }}
                    </a>
                    <Link v-else :href="link.url" :class="item" :aria-current="current(link) ? 'page' : undefined">
                        {{ link.label }}
                    </Link>
                </li>
            </ul>
        </nav>
    </details>
</template>
