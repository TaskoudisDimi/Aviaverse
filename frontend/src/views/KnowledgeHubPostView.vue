<template>
  <div class="min-h-full">
    <div class="bg-white border-b border-slate-200 px-4 sm:px-6 py-4">
      <div class="max-w-3xl mx-auto">
        <RouterLink to="/knowledge-hub" class="text-sm text-aviation-600 hover:text-aviation-700 font-medium">
          ‹ Back to Knowledge Hub
        </RouterLink>
      </div>
    </div>

    <div v-if="loading" class="flex justify-center py-16"><Spinner /></div>

    <div v-else-if="post" class="p-4 sm:p-6 max-w-3xl mx-auto space-y-4">
      <span class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-aviation-50 text-aviation-700 border border-aviation-200">
        {{ categoryLabel(post.category) }}
      </span>
      <h1 class="text-2xl font-bold text-white">{{ post.title }}</h1>
      <p class="text-sm text-slate-300">{{ formatDate(post.created_at) }}</p>

      <div class="bg-white border border-slate-200 rounded-2xl p-6 sm:p-8">
        <div class="prose prose-slate max-w-none prose-headings:font-semibold prose-h2:text-lg prose-h3:text-base
               prose-a:text-aviation-600 prose-img:rounded-xl"
          v-html="renderedContent" />
      </div>
    </div>

    <p v-else class="text-center text-slate-400 text-sm py-16">Article not found.</p>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { marked } from 'marked'
import { api } from '@/lib/api'
import Spinner from '@/components/Spinner.vue'

interface Post {
  id: number
  title: string
  category: string
  content: string
  created_at: string
}

const categories: Record<string, string> = {
  engineering_fundamentals: 'Engineering Fundamentals',
  aircraft_systems: 'Aircraft Systems Explained',
  maintenance_insights: 'Maintenance Insights',
  technical_articles: 'Technical Articles',
}
function categoryLabel(code: string) {
  return categories[code] ?? code
}

const route = useRoute()
const post = ref<Post | null>(null)
const loading = ref(true)

async function load() {
  loading.value = true
  try {
    const res = await api.get(`/api/v1/content/knowledge-hub/${route.params.id}`)
    post.value = res.data
  } catch {
    post.value = null
  } finally {
    loading.value = false
  }
}
onMounted(load)

const renderedContent = computed(() => post.value ? marked.parse(post.value.content) as string : '')

function formatDate(iso: string) {
  return new Date(iso).toLocaleDateString('en-GB', { year: 'numeric', month: 'short', day: 'numeric' })
}
</script>
