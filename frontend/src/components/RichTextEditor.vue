<template>
  <div class="border border-slate-300 rounded-xl overflow-hidden bg-white">
    <!-- Toolbar -->
    <div class="flex flex-wrap items-center gap-1 border-b border-slate-200 bg-slate-50 px-2 py-1.5">
      <button type="button" @click="editor?.chain().focus().toggleBold().run()"
        :class="btnClass(editor?.isActive('bold'))" title="Bold">
        <span class="font-bold">B</span>
      </button>
      <button type="button" @click="editor?.chain().focus().toggleItalic().run()"
        :class="btnClass(editor?.isActive('italic'))" title="Italic">
        <span class="italic">I</span>
      </button>
      <span class="w-px h-5 bg-slate-200 mx-1" />
      <button type="button" @click="editor?.chain().focus().toggleHeading({ level: 2 }).run()"
        :class="btnClass(editor?.isActive('heading', { level: 2 }))" title="Heading">H2</button>
      <button type="button" @click="editor?.chain().focus().toggleHeading({ level: 3 }).run()"
        :class="btnClass(editor?.isActive('heading', { level: 3 }))" title="Subheading">H3</button>
      <span class="w-px h-5 bg-slate-200 mx-1" />
      <button type="button" @click="editor?.chain().focus().toggleBulletList().run()"
        :class="btnClass(editor?.isActive('bulletList'))" title="Bullet list">
        <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8.25 6.75h12M8.25 12h12M8.25 17.25h12M3.75 6.75h.007v.008H3.75V6.75Zm.375 0a.375.375 0 1 1-.75 0 .375.375 0 0 1 .75 0ZM3.75 12h.007v.008H3.75V12Zm.375 0a.375.375 0 1 1-.75 0 .375.375 0 0 1 .75 0Zm-.375 5.25h.007v.008H3.75v-.008Zm.375 0a.375.375 0 1 1-.75 0 .375.375 0 0 1 .75 0Z" />
        </svg>
      </button>
      <button type="button" @click="editor?.chain().focus().toggleOrderedList().run()"
        :class="btnClass(editor?.isActive('orderedList'))" title="Numbered list">
        <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8.242 5.992h12m-12 6.003H20.24m-12 5.999h12M4.117 7.495v-3.75H2.99m1.126 3.75H2.99m1.126 0h1.125M3.991 11.994h1.125m-1.125 0h-1m1 5.998h1.125m-1.125 0h-1.125m0 0h1.125m-1.125 0v-.375c0-.621.504-1.125 1.125-1.125h.001c.62 0 1.124.504 1.124 1.125v.375m0 0v.375c0 .621-.504 1.125-1.125 1.125h-.001" />
        </svg>
      </button>
      <span class="w-px h-5 bg-slate-200 mx-1" />
      <button type="button" @click="setLink" :class="btnClass(editor?.isActive('link'))" title="Link">
        <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13.19 8.688a4.5 4.5 0 0 1 1.242 7.244l-4.5 4.5a4.5 4.5 0 0 1-6.364-6.364l1.757-1.757m13.35-.622 1.757-1.757a4.5 4.5 0 0 0-6.364-6.364l-4.5 4.5a4.5 4.5 0 0 0 1.242 7.244" />
        </svg>
      </button>
      <button type="button" @click="pickImage" title="Insert image">
        <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M2.25 15.75l5.159-5.159a2.25 2.25 0 0 1 3.182 0l5.159 5.159m-1.5-1.5 1.409-1.409a2.25 2.25 0 0 1 3.182 0l2.909 2.909M3 21h18a1.5 1.5 0 0 0 1.5-1.5V4.5A1.5 1.5 0 0 0 21 3H3a1.5 1.5 0 0 0-1.5 1.5v15A1.5 1.5 0 0 0 3 21Zm12.75-13.5h.008v.008h-.008V7.5Zm.375 0a.375.375 0 1 1-.75 0 .375.375 0 0 1 .75 0Z" />
        </svg>
      </button>
      <input ref="fileInput" type="file" accept="image/png,image/jpeg,image/gif,image/webp" class="hidden" @change="uploadImage" />
      <span v-if="uploading" class="text-xs text-slate-400 ml-1">Uploading…</span>
    </div>

    <EditorContent :editor="editor"
      class="prose prose-slate max-w-none px-4 py-3 min-h-[200px] max-h-[500px] overflow-y-auto focus:outline-none
             prose-headings:font-semibold prose-h2:text-lg prose-h3:text-base prose-a:text-aviation-600 prose-img:rounded-lg" />
  </div>
</template>

<script setup lang="ts">
import { ref, onBeforeUnmount, watch } from 'vue'
import { Editor, EditorContent } from '@tiptap/vue-3'
import StarterKit from '@tiptap/starter-kit'
import ImageExtension from '@tiptap/extension-image'
import LinkExtension from '@tiptap/extension-link'
import Placeholder from '@tiptap/extension-placeholder'
import { api } from '@/lib/api'

const props = defineProps<{ modelValue: string }>()
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()

const editor = new Editor({
  content: props.modelValue,
  extensions: [
    StarterKit,
    LinkExtension.configure({ openOnClick: false }),
    ImageExtension,
    Placeholder.configure({ placeholder: 'Write the article…' }),
  ],
  onUpdate: ({ editor: e }) => emit('update:modelValue', e.getHTML()),
})

watch(() => props.modelValue, (val) => {
  if (val !== editor.getHTML()) editor.commands.setContent(val, false)
})

onBeforeUnmount(() => editor.destroy())

function btnClass(active: boolean | undefined) {
  return [
    'px-2 py-1 rounded-lg text-sm transition-colors',
    active ? 'bg-aviation-100 text-aviation-700' : 'text-slate-600 hover:bg-slate-200',
  ]
}

function setLink() {
  const previousUrl = editor.getAttributes('link').href as string | undefined
  const url = window.prompt('Link URL', previousUrl ?? 'https://')
  if (url === null) return
  if (url === '') {
    editor.chain().focus().extendMarkRange('link').unsetLink().run()
    return
  }
  editor.chain().focus().extendMarkRange('link').setLink({ href: url }).run()
}

const fileInput = ref<HTMLInputElement | null>(null)
const uploading = ref(false)

function pickImage() {
  fileInput.value?.click()
}

async function uploadImage(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  uploading.value = true
  try {
    const formData = new FormData()
    formData.append('file', file)
    const res = await api.post('/api/v1/content/admin/knowledge-hub/upload-image', formData)
    editor.chain().focus().setImage({ src: res.data.url }).run()
  } catch {
    window.alert('Could not upload image.')
  } finally {
    uploading.value = false
    input.value = ''
  }
}
</script>
