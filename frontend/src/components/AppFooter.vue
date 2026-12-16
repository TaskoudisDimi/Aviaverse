<template>
  <footer class="relative z-10 bg-navy-800 border-t border-white/10 mt-12">
    <div class="max-w-5xl mx-auto px-4 sm:px-6 py-6 flex flex-col sm:flex-row items-center justify-between gap-3 text-xs text-slate-400">
      <p>&copy; {{ year }} VJet-Academy &middot; EASA Part-66 Training</p>
      <div class="flex items-center gap-4">
        <RouterLink to="/terms" class="hover:text-aviation-300 transition-colors">Terms</RouterLink>
        <RouterLink to="/privacy" class="hover:text-aviation-300 transition-colors">Privacy</RouterLink>
        <RouterLink to="/cookies" class="hover:text-aviation-300 transition-colors">Cookies</RouterLink>
        <a href="mailto:vjetacademy@gmail.com" @click="copyEmail"
          class="hover:text-aviation-300 transition-colors">
          {{ copied ? 'Copied to clipboard ✓' : 'Contact: vjetacademy@gmail.com' }}
        </a>
      </div>
    </div>
    <div class="max-w-5xl mx-auto px-4 sm:px-6 pb-4 text-center sm:text-right">
      <a href="https://task-code.com" target="_blank" rel="noopener"
        class="text-[11px] text-slate-500 hover:text-slate-400 transition-colors">
        Powered by task-code.com
      </a>
    </div>
  </footer>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { RouterLink } from 'vue-router'

const year = new Date().getFullYear()
const copied = ref(false)

// mailto: silently does nothing when no mail client is configured — copy the
// address too so the link is still useful either way.
async function copyEmail() {
  try {
    await navigator.clipboard.writeText('vjetacademy@gmail.com')
    copied.value = true
    setTimeout(() => { copied.value = false }, 2000)
  } catch {}
}
</script>
