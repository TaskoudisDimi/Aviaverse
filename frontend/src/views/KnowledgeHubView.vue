<template>
  <div class="min-h-full">
    <div class="bg-white border-b border-slate-200 px-4 sm:px-6 py-8">
      <div class="max-w-5xl mx-auto text-center">
        <h1 class="text-2xl font-bold text-slate-900">Knowledge Hub</h1>
        <p class="text-slate-500 text-sm mt-1 max-w-2xl mx-auto">
          Articles and insights on aircraft maintenance engineering, beyond the exam syllabus.
        </p>
      </div>
    </div>

    <div class="p-4 sm:p-6 max-w-5xl mx-auto space-y-6">
      <div class="flex flex-wrap gap-2">
        <button @click="activeCategory = ''"
          class="px-4 py-2 rounded-xl text-sm font-medium transition-colors"
          :class="activeCategory === '' ? 'bg-aviation-500 text-white' : 'bg-white border border-slate-200 text-slate-600 hover:border-slate-300'">
          All
        </button>
        <button v-for="cat in categories" :key="cat.code" @click="activeCategory = cat.code"
          class="px-4 py-2 rounded-xl text-sm font-medium transition-colors"
          :class="activeCategory === cat.code ? 'bg-aviation-500 text-white' : 'bg-white border border-slate-200 text-slate-600 hover:border-slate-300'">
          {{ cat.label }}
        </button>
      </div>

      <div v-if="loading" class="flex justify-center py-16"><Spinner /></div>

      <div v-else-if="posts.length" class="grid sm:grid-cols-2 gap-5">
        <RouterLink v-for="p in posts" :key="p.id" :to="`/knowledge-hub/${p.id}`"
          class="group bg-white border border-slate-200 rounded-2xl p-5 flex flex-col gap-2
                 hover:border-aviation-300 hover:shadow-lg hover:shadow-aviation-100 transition-all">
          <span class="inline-flex self-start items-center px-2 py-0.5 rounded-full text-xs font-medium bg-aviation-50 text-aviation-700 border border-aviation-200">
            {{ categoryLabel(p.category) }}
          </span>
          <h3 class="text-base font-semibold text-slate-900 group-hover:text-aviation-600 transition-colors">
            {{ p.title }}
          </h3>
          <p class="text-sm text-slate-500 line-clamp-3">{{ excerpt(p.content) }}</p>
          <span class="text-xs text-slate-400 mt-auto pt-2">{{ formatDate(p.created_at) }}</span>
        </RouterLink>
      </div>

      <p v-else class="text-center text-slate-400 text-sm py-16">
        {{ activeCategory ? 'No articles in this category yet.' : 'No articles yet — check back soon.' }}
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, onMounted } from 'vue'
import { RouterLink } from 'vue-router'
import { api } from '@/lib/api'
import Spinner from '@/components/Spinner.vue'

interface Post {
  id: number
  title: string
  category: string
  content: string
  created_at: string
}

const categories = [
  { code: 'engineering_fundamentals', label: 'Engineering Fundamentals' },
  { code: 'aircraft_systems', label: 'Aircraft Systems Explained' },
  { code: 'maintenance_insights', label: 'Maintenance Insights' },
  { code: 'technical_articles', label: 'Technical Articles' },
]

function categoryLabel(code: string) {
  return categories.find(c => c.code === code)?.label ?? code
}

const activeCategory = ref('')
const posts = ref<Post[]>([])
const loading = ref(true)

async function load() {
  loading.value = true
  try {
    const params = activeCategory.value ? { category: activeCategory.value } : {}
    const res = await api.get('/api/v1/content/knowledge-hub', { params })
    posts.value = res.data
  } finally {
    loading.value = false
  }
}

watch(activeCategory, load)
onMounted(load)

function excerpt(content: string) {
  const plain = content.replace(/[#*_`>[\]()!-]/g, ' ').replace(/\s+/g, ' ').trim()
  return plain.length > 160 ? plain.slice(0, 160) + '…' : plain
}

function formatDate(iso: string) {
  return new Date(iso).toLocaleDateString('en-GB', { year: 'numeric', month: 'short', day: 'numeric' })
}
</script>
