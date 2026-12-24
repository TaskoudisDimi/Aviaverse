<template>
  <div class="p-4 sm:p-6 max-w-6xl mx-auto space-y-6">
    <div>
      <h1 class="text-2xl font-bold text-white">Admin</h1>
      <p class="text-slate-300 text-sm mt-1">{{ users.length }} accounts</p>
    </div>

    <div v-if="notice" class="bg-green-50 border border-green-200 rounded-lg px-4 py-3 text-green-700 text-sm">
      {{ notice }}
    </div>
    <div v-if="error" class="bg-red-50 border border-red-200 rounded-lg px-4 py-3 text-red-600 text-sm">
      {{ error }}
    </div>

    <div class="flex gap-1 border-b border-white/15">
      <button v-for="t in ['users', 'transactions', 'organisations', 'questions', 'knowledge', 'reviews']" :key="t" @click="tab = t as typeof tab"
        class="px-4 py-2.5 text-sm font-medium border-b-2 -mb-px transition-colors capitalize"
        :class="tab === t ? 'border-aviation-400 text-aviation-300' : 'border-transparent text-slate-300 hover:text-white'">
        {{ t }}
      </button>
    </div>

    <input v-if="tab === 'users'" v-model="search" type="text" placeholder="Search by name or email…"
      class="w-full sm:max-w-sm bg-white border border-slate-300 rounded-xl px-4 py-2.5 text-sm text-slate-900
             focus:outline-none focus:ring-2 focus:ring-aviation-500 focus:border-transparent" />

    <div v-if="tab === 'users' && loading" class="flex justify-center py-12">
      <Spinner />
    </div>

    <div v-else-if="tab === 'users'" class="bg-white border border-slate-200 rounded-2xl overflow-hidden">
      <div class="overflow-x-auto">
        <table class="w-full text-sm">
          <thead>
            <tr class="border-b border-slate-200 text-left text-xs text-slate-400 uppercase tracking-wide">
              <th class="px-4 py-3 font-medium">User</th>
              <th class="px-4 py-3 font-medium">Licence</th>
              <th class="px-4 py-3 font-medium">Plan</th>
              <th class="px-4 py-3 font-medium">Admin</th>
              <th class="px-4 py-3 font-medium">Joined</th>
              <th class="px-4 py-3 font-medium text-right">Actions</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="u in filteredUsers" :key="u.id" class="border-b border-slate-100 last:border-0 align-top">
              <td class="px-4 py-3">
                <p class="font-medium text-slate-900">{{ u.full_name }}</p>
                <p class="text-slate-400 text-xs">{{ u.email }}</p>
              </td>
              <td class="px-4 py-3">
                <div v-if="editingId === u.id" class="relative w-24">
                  <select v-model="editForm.licenceType"
                    class="appearance-none bg-none bg-white border border-slate-300 rounded-lg pl-2 pr-6 py-1 text-sm text-slate-900 w-full">
                    <option value="B1.1">B1.1</option>
                    <option value="B2">B2</option>
                    <option value="all">all</option>
                  </select>
                  <svg class="pointer-events-none absolute right-1.5 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-slate-400"
                    fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
                  </svg>
                </div>
                <span v-else class="text-slate-700">{{ u.licence_type }}</span>
              </td>
              <td class="px-4 py-3">
                <div v-if="editingId === u.id" class="relative w-40">
                  <select v-model="editForm.planCode"
                    class="appearance-none bg-none bg-white border border-slate-300 rounded-lg pl-2 pr-6 py-1 text-sm text-slate-900 w-full">
                    <option v-for="p in allPlans" :key="p.code" :value="p.code">{{ p.name }}</option>
                  </select>
                  <svg class="pointer-events-none absolute right-1.5 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-slate-400"
                    fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
                  </svg>
                </div>
                <span v-else class="text-slate-700">
                  <template v-if="u.custom_module_codes?.length">
                    <span class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-aviation-50 text-aviation-700 border border-aviation-200">
                      Custom access
                    </span>
                    <span class="block text-xs text-slate-400 mt-0.5">{{ u.custom_module_codes.join(', ') }}</span>
                  </template>
                  <template v-else>{{ u.plan_name ?? '—' }}</template>
                </span>
              </td>
              <td class="px-4 py-3">
                <input v-if="editingId === u.id" type="checkbox" v-model="editForm.isAdmin" class="w-4 h-4" />
                <span v-else-if="u.is_admin" class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-aviation-50 text-aviation-700 border border-aviation-200">Admin</span>
                <span v-else class="text-slate-300">—</span>
              </td>
              <td class="px-4 py-3 text-slate-500 text-xs whitespace-nowrap">{{ formatDate(u.created_at) }}</td>
              <td class="px-4 py-3 text-right whitespace-nowrap">
                <template v-if="editingId === u.id">
                  <div class="inline-flex gap-1.5">
                    <AdminActionButton variant="primary" @click="save(u)" :disabled="saving">
                      {{ saving ? 'Saving…' : 'Save' }}
                    </AdminActionButton>
                    <AdminActionButton variant="ghost" @click="editingId = null">Cancel</AdminActionButton>
                  </div>
                </template>
                <template v-else>
                  <div class="inline-flex gap-1.5">
                    <AdminActionButton variant="edit" @click="startEdit(u)">Edit</AdminActionButton>
                    <AdminActionButton variant="ghost" @click="openCustomAccess(u)">Custom access</AdminActionButton>
                    <AdminActionButton variant="delete" @click="confirmDelete(u)">Delete</AdminActionButton>
                  </div>
                </template>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <p v-if="!loading && !filteredUsers.length" class="text-center text-slate-400 text-sm py-10">No matching users.</p>
    </div>

    <!-- Transactions tab -->
    <template v-else-if="tab === 'transactions'">
      <div class="flex flex-col sm:flex-row sm:items-end gap-3 sm:justify-between">
        <div class="flex gap-3">
          <div>
            <label class="block text-xs text-slate-400 uppercase tracking-wide mb-1">From</label>
            <input v-model="txFrom" type="date"
              class="bg-white border border-slate-300 rounded-xl px-3 py-2 text-sm text-slate-900
                     focus:outline-none focus:ring-2 focus:ring-aviation-500" />
          </div>
          <div>
            <label class="block text-xs text-slate-400 uppercase tracking-wide mb-1">To</label>
            <input v-model="txTo" type="date"
              class="bg-white border border-slate-300 rounded-xl px-3 py-2 text-sm text-slate-900
                     focus:outline-none focus:ring-2 focus:ring-aviation-500" />
          </div>
        </div>
        <button @click="exportCsv" :disabled="!transactions.length"
          class="bg-aviation-500 hover:bg-aviation-600 disabled:opacity-40 text-white text-sm font-medium
                 px-4 py-2.5 rounded-xl transition-colors self-start">
          Export CSV
        </button>
      </div>

      <div v-if="txLoading" class="flex justify-center py-12"><Spinner /></div>

      <div v-else class="bg-white border border-slate-200 rounded-2xl overflow-hidden">
        <div class="overflow-x-auto">
          <table class="w-full text-sm">
            <thead>
              <tr class="border-b border-slate-200 text-left text-xs text-slate-400 uppercase tracking-wide">
                <th class="px-4 py-3 font-medium">Date</th>
                <th class="px-4 py-3 font-medium">Customer</th>
                <th class="px-4 py-3 font-medium">Description</th>
                <th class="px-4 py-3 font-medium text-right">Amount</th>
                <th class="px-4 py-3 font-medium text-right">Actions</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="t in transactions" :key="t.id" class="border-b border-slate-100 last:border-0">
                <td class="px-4 py-3 text-slate-500 text-xs whitespace-nowrap">{{ formatDateTime(t.created_at) }}</td>
                <td class="px-4 py-3">
                  <p class="font-medium text-slate-900">{{ t.user_name }}</p>
                  <p class="text-slate-400 text-xs">{{ t.user_email }}</p>
                </td>
                <td class="px-4 py-3 text-slate-700">{{ t.description }}</td>
                <td class="px-4 py-3 text-right font-medium text-slate-900 whitespace-nowrap">
                  {{ formatAmount(t.amount_cents, t.currency) }}
                </td>
                <td class="px-4 py-3 text-right whitespace-nowrap">
                  <AdminActionButton variant="delete" @click="txDeleteTarget = t">Delete</AdminActionButton>
                </td>
              </tr>
            </tbody>
            <tfoot v-if="transactions.length">
              <tr class="border-t-2 border-slate-200">
                <td colspan="3" class="px-4 py-3 text-right text-xs font-semibold text-slate-500 uppercase tracking-wide">Total</td>
                <td class="px-4 py-3 text-right font-bold text-slate-900">{{ totalFormatted }}</td>
                <td></td>
              </tr>
            </tfoot>
          </table>
        </div>
        <p v-if="!txLoading && !transactions.length" class="text-center text-slate-400 text-sm py-10">No transactions in this period.</p>
      </div>
    </template>

    <!-- Organisations tab -->
    <template v-else-if="tab === 'organisations'">
      <form @submit.prevent="createOrg" class="bg-white border border-slate-200 rounded-2xl p-4 flex flex-col sm:flex-row gap-3 sm:items-end">
        <div class="flex-1 min-w-[10rem]">
          <label class="block text-xs text-slate-400 uppercase tracking-wide mb-1">School / organisation name</label>
          <input v-model="newOrg.name" required type="text" placeholder="e.g. Hellenic Wings Flight School"
            class="w-full bg-white border border-slate-300 rounded-xl px-3 py-2 text-sm text-slate-900 focus:outline-none focus:ring-2 focus:ring-aviation-500" />
        </div>
        <div class="flex-1 min-w-[10rem]">
          <label class="block text-xs text-slate-400 uppercase tracking-wide mb-1">Contact email</label>
          <input v-model="newOrg.contact_email" type="email" placeholder="contact@school.com"
            class="w-full bg-white border border-slate-300 rounded-xl px-3 py-2 text-sm text-slate-900 focus:outline-none focus:ring-2 focus:ring-aviation-500" />
        </div>
        <div class="w-24">
          <label class="block text-xs text-slate-400 uppercase tracking-wide mb-1">Trial days</label>
          <input v-model.number="newOrg.trial_days" type="number" min="1" placeholder="14"
            class="w-full bg-white border border-slate-300 rounded-xl px-3 py-2 text-sm text-slate-900 focus:outline-none focus:ring-2 focus:ring-aviation-500" />
        </div>
        <button type="submit" :disabled="orgCreating"
          class="bg-aviation-500 hover:bg-aviation-600 disabled:opacity-40 text-white text-sm font-medium px-4 py-2.5 rounded-xl transition-colors">
          {{ orgCreating ? 'Adding…' : 'Add organisation' }}
        </button>
      </form>

      <div v-if="orgsLoading" class="flex justify-center py-12"><Spinner /></div>

      <div v-else class="bg-white border border-slate-200 rounded-2xl overflow-hidden">
        <div class="overflow-x-auto">
          <table class="w-full text-sm">
            <thead>
              <tr class="border-b border-slate-200 text-left text-xs text-slate-400 uppercase tracking-wide">
                <th class="px-4 py-3 font-medium">Organisation</th>
                <th class="px-4 py-3 font-medium">Contact</th>
                <th class="px-4 py-3 font-medium">Trial</th>
                <th class="px-4 py-3 font-medium">Invited</th>
                <th class="px-4 py-3 font-medium">Accepted</th>
                <th class="px-4 py-3 font-medium text-right">Actions</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="o in organisations" :key="o.id" class="border-b border-slate-100 last:border-0 align-top">
                <template v-if="editingOrgId === o.id">
                  <td class="px-4 py-3">
                    <input v-model="orgEditForm.name" type="text"
                      class="w-full bg-white border border-slate-300 rounded-lg px-2 py-1 text-sm text-slate-900" />
                  </td>
                  <td class="px-4 py-3">
                    <input v-model="orgEditForm.contact_name" type="text" placeholder="Contact name"
                      class="w-full bg-white border border-slate-300 rounded-lg px-2 py-1 text-xs text-slate-900 mb-1" />
                    <input v-model="orgEditForm.contact_email" type="email" placeholder="Contact email"
                      class="w-full bg-white border border-slate-300 rounded-lg px-2 py-1 text-xs text-slate-900" />
                  </td>
                  <td class="px-4 py-3">
                    <input v-model.number="orgEditForm.trial_days" type="number" min="1"
                      class="w-20 bg-white border border-slate-300 rounded-lg px-2 py-1 text-sm text-slate-900" />
                  </td>
                  <td class="px-4 py-3 text-slate-700">{{ o.invited_count }}</td>
                  <td class="px-4 py-3 text-slate-700">{{ o.accepted_count }}</td>
                  <td class="px-4 py-3 text-right whitespace-nowrap">
                    <div class="inline-flex gap-1.5">
                      <AdminActionButton variant="primary" @click="saveOrgEdit(o)" :disabled="orgEditSaving">
                        {{ orgEditSaving ? 'Saving…' : 'Save' }}
                      </AdminActionButton>
                      <AdminActionButton variant="ghost" @click="editingOrgId = null">Cancel</AdminActionButton>
                    </div>
                  </td>
                </template>
                <template v-else>
                  <td class="px-4 py-3 font-medium text-slate-900">{{ o.name }}</td>
                  <td class="px-4 py-3 text-slate-500 text-xs">
                    <p v-if="o.contact_name">{{ o.contact_name }}</p>
                    <p>{{ o.contact_email ?? '—' }}</p>
                  </td>
                  <td class="px-4 py-3 text-slate-700">{{ o.trial_days }} days</td>
                  <td class="px-4 py-3 text-slate-700">{{ o.invited_count }}</td>
                  <td class="px-4 py-3 text-slate-700">{{ o.accepted_count }}</td>
                  <td class="px-4 py-3 text-right whitespace-nowrap">
                    <div class="inline-flex gap-1.5">
                      <AdminActionButton variant="ghost" @click="openOrg(o)">Manage invites</AdminActionButton>
                      <AdminActionButton variant="edit" @click="startEditOrg(o)">Edit</AdminActionButton>
                      <AdminActionButton variant="delete" @click="orgDeleteTarget = o">Delete</AdminActionButton>
                    </div>
                  </td>
                </template>
              </tr>
            </tbody>
          </table>
        </div>
        <p v-if="!orgsLoading && !organisations.length" class="text-center text-slate-400 text-sm py-10">No organisations yet — add one above.</p>
      </div>
    </template>

    <!-- Reviews tab -->
    <template v-else-if="tab === 'reviews'">
      <div v-if="reviewsLoading" class="flex justify-center py-12"><Spinner /></div>
      <div v-else class="bg-white border border-slate-200 rounded-2xl overflow-hidden">
        <div class="overflow-x-auto">
          <table class="w-full text-sm">
            <thead>
              <tr class="border-b border-slate-200 text-left text-xs text-slate-400 uppercase tracking-wide">
                <th class="px-4 py-3 font-medium">Reviewer</th>
                <th class="px-4 py-3 font-medium">Module</th>
                <th class="px-4 py-3 font-medium">Rating</th>
                <th class="px-4 py-3 font-medium">Comment</th>
                <th class="px-4 py-3 font-medium">Date</th>
                <th class="px-4 py-3 font-medium text-right">Actions</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="r in reviews" :key="r.id" class="border-b border-slate-100 last:border-0 align-top">
                <template v-if="editingReviewId === r.id">
                  <td class="px-4 py-3">
                    <p class="font-medium text-slate-900">{{ r.user_name }}</p>
                    <p class="text-slate-400 text-xs">{{ r.user_email }}</p>
                  </td>
                  <td class="px-4 py-3 text-slate-700">{{ r.module_title ?? 'Overall platform' }}</td>
                  <td class="px-4 py-3">
                    <select v-model.number="reviewEditForm.rating"
                      class="bg-white border border-slate-300 rounded-lg px-2 py-1 text-sm text-slate-900">
                      <option v-for="n in [1, 2, 3, 4, 5]" :key="n" :value="n">{{ n }}</option>
                    </select>
                  </td>
                  <td class="px-4 py-3">
                    <textarea v-model="reviewEditForm.comment" rows="2"
                      class="w-full bg-white border border-slate-300 rounded-lg px-2 py-1 text-sm text-slate-900"></textarea>
                  </td>
                  <td class="px-4 py-3 text-slate-500 text-xs whitespace-nowrap">{{ formatDateTime(r.created_at) }}</td>
                  <td class="px-4 py-3 text-right whitespace-nowrap">
                    <div class="inline-flex gap-1.5">
                      <AdminActionButton variant="primary" @click="saveReviewEdit(r)" :disabled="reviewEditSaving">
                        {{ reviewEditSaving ? 'Saving…' : 'Save' }}
                      </AdminActionButton>
                      <AdminActionButton variant="ghost" @click="editingReviewId = null">Cancel</AdminActionButton>
                    </div>
                  </td>
                </template>
                <template v-else>
                  <td class="px-4 py-3">
                    <p class="font-medium text-slate-900">{{ r.user_name }}</p>
                    <p class="text-slate-400 text-xs">{{ r.user_email }}</p>
                  </td>
                  <td class="px-4 py-3 text-slate-700">{{ r.module_title ?? 'Overall platform' }}</td>
                  <td class="px-4 py-3 text-slate-700">{{ r.rating }} / 5</td>
                  <td class="px-4 py-3 text-slate-700 max-w-xs">{{ r.comment ?? '—' }}</td>
                  <td class="px-4 py-3 text-slate-500 text-xs whitespace-nowrap">{{ formatDateTime(r.created_at) }}</td>
                  <td class="px-4 py-3 text-right whitespace-nowrap">
                    <AdminActionButton variant="edit" @click="startEditReview(r)">Edit</AdminActionButton>
                  </td>
                </template>
              </tr>
            </tbody>
          </table>
        </div>
        <p v-if="!reviewsLoading && !reviews.length" class="text-center text-slate-400 text-sm py-10">No reviews yet.</p>
      </div>
    </template>

    <!-- Questions tab -->
    <template v-else-if="tab === 'questions'">
      <div class="bg-white border border-slate-200 rounded-2xl p-4">
        <label class="block text-xs text-slate-400 uppercase tracking-wide mb-1">Find a question</label>
        <div class="relative">
          <input v-model="questionSearch" @keyup.enter="searchQuestions" type="text"
            placeholder="Paste a phrase from the question (at least 3 characters)…"
            class="w-full bg-white border border-slate-300 rounded-xl pl-4 pr-10 py-2.5 text-sm text-slate-900 focus:outline-none focus:ring-2 focus:ring-aviation-500" />
          <svg v-if="questionSearching" class="animate-spin absolute right-3 top-1/2 -translate-y-1/2 h-4 w-4 text-aviation-400"
            xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
          </svg>
        </div>
      </div>

      <div v-if="questionResults.length" class="space-y-3">
        <div v-for="q in questionResults" :key="q.id" class="bg-white border border-slate-200 rounded-2xl p-4">
          <template v-if="editingQuestionId === q.id">
            <label class="block text-xs text-slate-400 uppercase tracking-wide mb-1">Question</label>
            <textarea v-model="questionEditForm.text" rows="2"
              class="w-full bg-white border border-slate-300 rounded-xl px-3 py-2 text-sm text-slate-900 mb-3 focus:outline-none focus:ring-2 focus:ring-aviation-500"></textarea>

            <label class="block text-xs text-slate-400 uppercase tracking-wide mb-1">Options (mark the correct one)</label>
            <div class="space-y-2 mb-3">
              <div v-for="(opt, i) in questionEditForm.options" :key="i" class="flex items-center gap-2">
                <input type="radio" :name="`correct-${q.id}`" :checked="opt.correct"
                  @change="questionEditForm.options.forEach((o, j) => o.correct = j === i)" class="w-4 h-4 flex-shrink-0" />
                <input v-model="opt.text" type="text"
                  class="flex-1 bg-white border border-slate-300 rounded-lg px-2 py-1 text-sm text-slate-900" />
                <button v-if="questionEditForm.options.length > 2" @click="questionEditForm.options.splice(i, 1)"
                  class="text-red-400 hover:text-red-600 text-xs flex-shrink-0">Remove</button>
              </div>
              <button v-if="questionEditForm.options.length < 4" @click="questionEditForm.options.push({ text: '', correct: false })"
                class="text-aviation-600 hover:text-aviation-700 text-xs font-medium">+ Add option</button>
            </div>

            <label class="block text-xs text-slate-400 uppercase tracking-wide mb-1">Explanation (shown to students after they submit an exam)</label>
            <textarea v-model="questionEditForm.explanation" rows="3" placeholder="Why is the correct answer correct?"
              class="w-full bg-white border border-slate-300 rounded-xl px-3 py-2 text-sm text-slate-900 mb-3 focus:outline-none focus:ring-2 focus:ring-aviation-500"></textarea>

            <div class="flex justify-end gap-3">
              <button @click="editingQuestionId = null" class="text-sm font-medium text-slate-500 hover:text-slate-700 px-4 py-2 rounded-xl">Cancel</button>
              <button @click="saveQuestion(q)" :disabled="questionSaving"
                class="bg-aviation-500 hover:bg-aviation-600 disabled:opacity-40 text-white text-sm font-medium px-4 py-2 rounded-xl transition-colors">
                {{ questionSaving ? 'Saving…' : 'Save' }}
              </button>
            </div>
          </template>
          <template v-else>
            <div class="flex items-start justify-between gap-3 mb-2">
              <p class="text-sm font-medium text-slate-900">{{ q.text }}</p>
              <span class="text-xs text-slate-400 whitespace-nowrap">{{ q.module_code }} · {{ q.subject_code }}</span>
            </div>
            <ul class="text-sm text-slate-600 mb-2 space-y-0.5">
              <li v-for="o in q.options" :key="o.id" :class="{ 'text-green-700 font-medium': o.correct }">
                {{ o.correct ? '✓' : '—' }} {{ o.text }}
              </li>
            </ul>
            <p v-if="q.explanation" class="text-xs text-aviation-700 bg-aviation-50 border border-aviation-100 rounded-lg px-3 py-2 mb-2">
              {{ q.explanation }}
            </p>
            <p v-else class="text-xs text-slate-400 italic mb-2">No explanation written yet.</p>
            <AdminActionButton variant="edit" @click="startEditQuestion(q)">Edit</AdminActionButton>
          </template>
        </div>
      </div>
      <p v-else-if="questionSearched" class="text-center text-slate-400 text-sm py-6">No questions matched that text.</p>

      <div class="bg-white border border-slate-200 rounded-2xl p-4">
        <h3 class="text-sm font-semibold text-slate-900 mb-3">Add a new question</h3>

        <div class="grid sm:grid-cols-2 gap-3 mb-3">
          <div>
            <label class="block text-xs text-slate-400 uppercase tracking-wide mb-1">Module</label>
            <div class="relative">
              <select v-model="newQuestionModuleId" @change="loadNewQuestionSubjects"
                class="appearance-none bg-none w-full bg-white border border-slate-300 rounded-xl pl-3 pr-8 py-2 text-sm text-slate-900">
                <option value="">Select a module…</option>
                <option v-for="m in allModules" :key="m.code" :value="m.id">{{ m.code }} — {{ m.title }}</option>
              </select>
              <svg class="pointer-events-none absolute right-2.5 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-slate-400"
                fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
              </svg>
            </div>
          </div>
          <div>
            <label class="block text-xs text-slate-400 uppercase tracking-wide mb-1">Subject</label>
            <div class="relative">
              <select v-model="newQuestionForm.subjectId" :disabled="!newQuestionSubjects.length"
                class="appearance-none bg-none w-full bg-white border border-slate-300 rounded-xl pl-3 pr-8 py-2 text-sm text-slate-900 disabled:opacity-50">
                <option value="">{{ newQuestionModuleId ? 'Select a subject…' : 'Pick a module first' }}</option>
                <option v-for="s in newQuestionSubjects" :key="s.id" :value="s.id">{{ s.code }} — {{ s.title }}</option>
              </select>
              <svg class="pointer-events-none absolute right-2.5 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-slate-400"
                fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
              </svg>
            </div>
          </div>
        </div>

        <label class="block text-xs text-slate-400 uppercase tracking-wide mb-1">Question</label>
        <textarea v-model="newQuestionForm.text" rows="2" placeholder="Write the question…"
          class="w-full bg-white border border-slate-300 rounded-xl px-3 py-2 text-sm text-slate-900 mb-3 focus:outline-none focus:ring-2 focus:ring-aviation-500"></textarea>

        <label class="block text-xs text-slate-400 uppercase tracking-wide mb-1">Options (mark the correct one)</label>
        <div class="space-y-2 mb-3">
          <div v-for="(opt, i) in newQuestionForm.options" :key="i" class="flex items-center gap-2">
            <input type="radio" name="new-question-correct" :checked="opt.correct"
              @change="newQuestionForm.options.forEach((o, j) => o.correct = j === i)" class="w-4 h-4 flex-shrink-0" />
            <input v-model="opt.text" type="text" :placeholder="`Option ${i + 1}`"
              class="flex-1 bg-white border border-slate-300 rounded-lg px-2 py-1 text-sm text-slate-900" />
            <button v-if="newQuestionForm.options.length > 2" @click="newQuestionForm.options.splice(i, 1)"
              class="text-red-400 hover:text-red-600 text-xs flex-shrink-0">Remove</button>
          </div>
          <button v-if="newQuestionForm.options.length < 4" @click="newQuestionForm.options.push({ text: '', correct: false })"
            class="text-aviation-600 hover:text-aviation-700 text-xs font-medium">+ Add option</button>
        </div>

        <label class="block text-xs text-slate-400 uppercase tracking-wide mb-1">Explanation (optional)</label>
        <textarea v-model="newQuestionForm.explanation" rows="2" placeholder="Why is the correct answer correct?"
          class="w-full bg-white border border-slate-300 rounded-xl px-3 py-2 text-sm text-slate-900 mb-3 focus:outline-none focus:ring-2 focus:ring-aviation-500"></textarea>

        <div class="flex justify-end">
          <button @click="createQuestion" :disabled="newQuestionSaving || !canCreateQuestion"
            class="bg-aviation-500 hover:bg-aviation-600 disabled:opacity-40 text-white text-sm font-medium px-4 py-2 rounded-xl transition-colors">
            {{ newQuestionSaving ? 'Adding…' : 'Add question' }}
          </button>
        </div>
      </div>

      <div class="bg-white border border-slate-200 rounded-2xl p-4">
        <h3 class="text-sm font-semibold text-slate-900 mb-1">Bulk upload / download</h3>
        <p class="text-xs text-slate-500 mb-3">
          Download a module's questions as a spreadsheet, edit it, then upload it again — rows with an id update
          that question, rows without one add a new question (needs module_code + subject_code filled in).
        </p>
        <div class="flex flex-wrap items-end gap-3">
          <div class="min-w-[12rem]">
            <label class="block text-xs text-slate-400 uppercase tracking-wide mb-1">Module</label>
            <div class="relative">
              <select v-model="bulkModuleId" class="appearance-none bg-none w-full bg-white border border-slate-300 rounded-xl pl-3 pr-8 py-2 text-sm text-slate-900">
                <option value="">All modules</option>
                <option v-for="m in allModules" :key="m.code" :value="m.id">{{ m.code }} — {{ m.title }}</option>
              </select>
              <svg class="pointer-events-none absolute right-2.5 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-slate-400"
                fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
              </svg>
            </div>
          </div>
          <button @click="downloadQuestionsCsv" :disabled="csvDownloading"
            class="bg-white border border-slate-300 hover:bg-slate-50 text-slate-700 text-sm font-medium px-4 py-2 rounded-xl transition-colors">
            {{ csvDownloading ? 'Downloading…' : 'Download CSV' }}
          </button>
          <label class="bg-aviation-500 hover:bg-aviation-600 text-white text-sm font-medium px-4 py-2 rounded-xl transition-colors cursor-pointer">
            {{ csvPreviewLoading ? 'Checking file…' : 'Upload CSV' }}
            <input type="file" accept=".csv" class="hidden" @change="uploadQuestionsCsv" :disabled="csvPreviewLoading" />
          </label>
        </div>
        <div v-if="csvImportResult" class="mt-3 text-sm">
          <p class="text-slate-700">Imported: {{ csvImportResult.created }} created, {{ csvImportResult.updated }} updated.</p>
          <ul v-if="csvImportResult.errors.length" class="text-red-600 text-xs mt-1 list-disc list-inside">
            <li v-for="(e, i) in csvImportResult.errors" :key="i">{{ e }}</li>
          </ul>
        </div>
      </div>
    </template>

    <!-- Knowledge Hub tab -->
    <template v-else>
      <div class="bg-white border border-slate-200 rounded-2xl p-4">
        <h3 class="text-sm font-semibold text-slate-900 mb-3">{{ editingPostId ? 'Edit article' : 'Add a new article' }}</h3>

        <label class="block text-xs text-slate-400 uppercase tracking-wide mb-1">Title</label>
        <input v-model="postForm.title" type="text" placeholder="Article title…"
          class="w-full bg-white border border-slate-300 rounded-xl px-3 py-2 text-sm text-slate-900 mb-3 focus:outline-none focus:ring-2 focus:ring-aviation-500" />

        <label class="block text-xs text-slate-400 uppercase tracking-wide mb-1">Category</label>
        <div class="relative mb-3 w-full sm:w-72">
          <select v-model="postForm.category" class="appearance-none bg-none w-full bg-white border border-slate-300 rounded-xl pl-3 pr-8 py-2 text-sm text-slate-900">
            <option v-for="c in knowledgeCategories" :key="c.code" :value="c.code">{{ c.label }}</option>
          </select>
          <svg class="pointer-events-none absolute right-2.5 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-slate-400"
            fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
          </svg>
        </div>

        <label class="block text-xs text-slate-400 uppercase tracking-wide mb-1">Content</label>
        <div class="mb-3">
          <RichTextEditor v-model="postForm.content" />
        </div>

        <label class="flex items-center gap-2 text-sm text-slate-700 mb-3">
          <input type="checkbox" v-model="postForm.published" class="w-4 h-4" />
          Published (visible to everyone immediately)
        </label>

        <div class="flex justify-end gap-3">
          <button v-if="editingPostId" @click="cancelEditPost" class="text-sm font-medium text-slate-500 hover:text-slate-700 px-4 py-2 rounded-xl">Cancel</button>
          <button @click="savePost" :disabled="postSaving || !postForm.title.trim() || !postForm.content.trim()"
            class="bg-aviation-500 hover:bg-aviation-600 disabled:opacity-40 text-white text-sm font-medium px-4 py-2 rounded-xl transition-colors">
            {{ postSaving ? 'Saving…' : editingPostId ? 'Save changes' : 'Add article' }}
          </button>
        </div>
      </div>

      <div v-if="postsLoading" class="flex justify-center py-12"><Spinner /></div>

      <div v-else class="space-y-3">
        <div v-for="p in knowledgePosts" :key="p.id" class="bg-white border border-slate-200 rounded-2xl p-4">
          <div class="flex items-start justify-between gap-3 mb-1">
            <div>
              <span class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-aviation-50 text-aviation-700 border border-aviation-200 mr-2">
                {{ knowledgeCategories.find(c => c.code === p.category)?.label ?? p.category }}
              </span>
              <span v-if="!p.published" class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-slate-100 text-slate-500 border border-slate-200">
                Draft
              </span>
            </div>
            <span class="text-xs text-slate-400 whitespace-nowrap">{{ new Date(p.created_at).toLocaleDateString('en-GB') }}</span>
          </div>
          <p class="text-sm font-medium text-slate-900 mb-2">{{ p.title }}</p>
          <div class="flex gap-1.5">
            <AdminActionButton variant="edit" @click="startEditPost(p)">Edit</AdminActionButton>
            <AdminActionButton variant="delete" @click="postDeleteTarget = p">Delete</AdminActionButton>
          </div>
        </div>
        <p v-if="!postsLoading && !knowledgePosts.length" class="text-center text-slate-400 text-sm py-10">No articles yet — add one above.</p>
      </div>
    </template>

    <!-- Delete article confirmation modal -->
    <Transition name="fade">
      <div v-if="postDeleteTarget" class="fixed inset-0 z-50 flex items-center justify-center p-4">
        <div class="absolute inset-0 bg-slate-900/40" @click="postDeleteTarget = null" />
        <div class="relative bg-white rounded-2xl shadow-xl w-full max-w-sm p-6">
          <h3 class="text-base font-semibold text-slate-900 mb-2">Delete this article?</h3>
          <p class="text-sm text-slate-500 mb-6">
            <span class="font-medium text-slate-700">{{ postDeleteTarget.title }}</span> will be permanently removed.
          </p>
          <div class="flex justify-end gap-3">
            <button @click="postDeleteTarget = null" class="text-sm font-medium text-slate-500 hover:text-slate-700 px-4 py-2 rounded-xl">Cancel</button>
            <button @click="performDeletePost" :disabled="postDeleting"
              class="text-sm font-medium bg-red-500 hover:bg-red-600 disabled:opacity-50 text-white px-4 py-2 rounded-xl transition-colors">
              {{ postDeleting ? 'Deleting…' : 'Delete article' }}
            </button>
          </div>
        </div>
      </div>
    </Transition>

    <!-- CSV import preview / confirm modal -->
    <Transition name="fade">
      <div v-if="csvPendingFile" class="fixed inset-0 z-50 flex items-center justify-center p-4">
        <div class="absolute inset-0 bg-slate-900/40" @click="!csvConfirming && cancelImport()" />
        <div class="relative bg-white rounded-2xl shadow-xl w-full max-w-lg p-6 max-h-[85vh] overflow-y-auto">
          <h3 class="text-base font-semibold text-slate-900 mb-1">Confirm import — {{ csvPendingFile.name }}</h3>

          <div v-if="csvPreviewLoading" class="flex justify-center py-8"><Spinner /></div>

          <template v-else-if="csvPreview">
            <p class="text-sm text-slate-600 mb-3">
              This will <span class="font-medium text-aviation-700">create {{ csvPreview.created }}</span> and
              <span class="font-medium text-aviation-700">update {{ csvPreview.updated }}</span> question(s).
              Nothing has been saved yet.
            </p>

            <div v-if="csvPreview.errors.length" class="mb-3">
              <p class="text-xs font-medium text-red-600 uppercase tracking-wide mb-1">
                {{ csvPreview.errors.length }} row(s) will be skipped
              </p>
              <ul class="text-red-600 text-xs list-disc list-inside max-h-28 overflow-y-auto">
                <li v-for="(e, i) in csvPreview.errors" :key="i">{{ e }}</li>
              </ul>
            </div>

            <div v-if="csvPreview.preview.length" class="mb-3">
              <div class="flex items-center justify-between mb-1">
                <p class="text-xs text-slate-400 uppercase tracking-wide">Preview ({{ csvPreview.preview.length }} rows)</p>
                <div v-if="previewTotalPages > 1" class="flex items-center gap-2 text-xs text-slate-500">
                  <button @click="previewPage = Math.max(1, previewPage - 1)" :disabled="previewPage === 1"
                    class="disabled:opacity-30 hover:text-aviation-600">‹ Prev</button>
                  <span>Page {{ previewPage }} / {{ previewTotalPages }}</span>
                  <button @click="previewPage = Math.min(previewTotalPages, previewPage + 1)" :disabled="previewPage === previewTotalPages"
                    class="disabled:opacity-30 hover:text-aviation-600">Next ›</button>
                </div>
              </div>
              <ul class="text-xs text-slate-600 max-h-56 overflow-y-auto space-y-1">
                <li v-for="p in pagedPreview" :key="p.row">
                  <span class="font-medium" :class="p.action === 'create' ? 'text-green-700' : 'text-aviation-700'">
                    {{ p.action === 'create' ? 'New' : 'Update' }}
                  </span> — {{ p.text }}
                </li>
              </ul>
            </div>

            <p v-if="!csvPreview.created && !csvPreview.updated" class="text-sm text-red-600 mb-3">
              Nothing in this file could be imported — check the errors above. This is probably the wrong file or format.
            </p>
          </template>

          <div class="flex justify-end gap-3 mt-2">
            <button @click="cancelImport" :disabled="csvConfirming" class="text-sm font-medium text-slate-500 hover:text-slate-700 px-4 py-2 rounded-xl">Cancel</button>
            <button @click="confirmImport" :disabled="csvConfirming || csvPreviewLoading || !csvPreview?.created && !csvPreview?.updated"
              class="bg-aviation-500 hover:bg-aviation-600 disabled:opacity-40 text-white text-sm font-medium px-4 py-2 rounded-xl transition-colors">
              {{ csvConfirming ? 'Importing…' : 'Confirm import' }}
            </button>
          </div>
        </div>
      </div>
    </Transition>

    <!-- Custom module access modal -->
    <Transition name="fade">
      <div v-if="customAccessTarget" class="fixed inset-0 z-50 flex items-center justify-center p-4">
        <div class="absolute inset-0 bg-slate-900/40" @click="customAccessTarget = null" />
        <div class="relative bg-white rounded-2xl shadow-xl w-full max-w-md p-6 max-h-[85vh] overflow-y-auto">
          <h3 class="text-base font-semibold text-slate-900 mb-1">Custom module access</h3>
          <p class="text-sm text-slate-500 mb-1">
            {{ customAccessTarget.full_name }} ({{ customAccessTarget.email }}) — grants exactly the modules
            checked below, for the given number of days, overriding their current plan's module access.
          </p>
          <p class="text-xs mb-4">
            <span class="text-slate-400">Currently enabled:</span>
            <span v-if="customAccessTarget.custom_module_codes?.length" class="text-aviation-700 font-medium">
              {{ customAccessTarget.custom_module_codes.join(', ') }}
            </span>
            <span v-else class="text-slate-400">none (plan default — {{ customAccessTarget.plan_name ?? 'no plan' }})</span>
          </p>

          <div class="grid grid-cols-2 gap-2 mb-4 max-h-72 overflow-y-auto">
            <label v-for="m in allModules" :key="m.code" class="flex items-center gap-2 text-sm text-slate-700">
              <input type="checkbox" v-model="customAccessForm.moduleCodes" :value="m.code" class="w-4 h-4" />
              {{ m.code }} — {{ m.title }}
            </label>
          </div>

          <div class="mb-4">
            <label class="block text-xs text-slate-400 uppercase tracking-wide mb-1">Days of access</label>
            <input v-model.number="customAccessForm.days" type="number" min="1"
              class="w-28 bg-white border border-slate-300 rounded-xl px-3 py-2 text-sm text-slate-900 focus:outline-none focus:ring-2 focus:ring-aviation-500" />
          </div>

          <div class="flex justify-end gap-3">
            <button @click="customAccessTarget = null" class="text-sm font-medium text-slate-500 hover:text-slate-700 px-4 py-2 rounded-xl">Cancel</button>
            <button @click="grantCustomAccess" :disabled="customAccessSaving || !customAccessForm.moduleCodes.length"
              class="bg-aviation-500 hover:bg-aviation-600 disabled:opacity-40 text-white text-sm font-medium px-4 py-2 rounded-xl transition-colors">
              {{ customAccessSaving ? 'Granting…' : 'Grant access' }}
            </button>
          </div>
        </div>
      </div>
    </Transition>

    <!-- Organisation detail / invites modal -->
    <Transition name="fade">
      <div v-if="orgDetail" class="fixed inset-0 z-50 flex items-center justify-center p-4">
        <div class="absolute inset-0 bg-slate-900/40" @click="orgDetail = null" />
        <div class="relative bg-white rounded-2xl shadow-xl w-full max-w-lg p-6 max-h-[85vh] overflow-y-auto">
          <h3 class="text-base font-semibold text-slate-900 mb-1">{{ orgDetail.organisation.name }}</h3>
          <p class="text-sm text-slate-500 mb-4">{{ orgDetail.organisation.trial_days }}-day trial on sign-up or login.</p>

          <form @submit.prevent="sendInvites" class="mb-5">
            <label class="block text-xs text-slate-400 uppercase tracking-wide mb-1">Invite emails (up to 10, one per line or comma-separated)</label>
            <textarea v-model="inviteEmailsText" rows="3" placeholder="student1@school.com, student2@school.com"
              class="w-full bg-white border border-slate-300 rounded-xl px-3 py-2 text-sm text-slate-900 focus:outline-none focus:ring-2 focus:ring-aviation-500"></textarea>
            <div class="flex justify-end mt-2">
              <button type="submit" :disabled="orgInviting"
                class="bg-aviation-500 hover:bg-aviation-600 disabled:opacity-40 text-white text-sm font-medium px-4 py-2 rounded-xl transition-colors">
                {{ orgInviting ? 'Sending…' : 'Send invites' }}
              </button>
            </div>
          </form>

          <table class="w-full text-sm">
            <thead>
              <tr class="border-b border-slate-200 text-left text-xs text-slate-400 uppercase tracking-wide">
                <th class="py-2 font-medium">Email</th>
                <th class="py-2 font-medium">Status</th>
                <th class="py-2 font-medium text-right">Actions</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="inv in orgDetail.invites" :key="inv.id" class="border-b border-slate-100 last:border-0 align-top">
                <td class="py-2">
                  <p class="text-slate-900">{{ inv.email }}</p>
                  <p v-if="inv.user_name" class="text-slate-400 text-xs">{{ inv.user_name }}</p>
                </td>
                <td class="py-2">
                  <span class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium"
                    :class="statusBadge(inv.status)">{{ inv.status }}</span>
                  <p v-if="inv.trial_expires_at" class="text-slate-400 text-xs mt-1">until {{ formatDate(inv.trial_expires_at) }}</p>
                </td>
                <td class="py-2 text-right">
                  <button v-if="inv.status === 'pending'" @click="revokeInvite(inv)" class="text-red-500 hover:text-red-600 text-xs font-medium">Revoke</button>
                </td>
              </tr>
            </tbody>
          </table>
          <p v-if="!orgDetail.invites.length" class="text-center text-slate-400 text-sm py-6">No invites sent yet.</p>

          <div class="flex justify-end mt-4">
            <button @click="orgDetail = null" class="text-sm font-medium text-slate-500 hover:text-slate-700 px-4 py-2 rounded-xl">Close</button>
          </div>
        </div>
      </div>
    </Transition>

    <!-- Delete confirmation modal -->
    <Transition name="fade">
      <div v-if="deleteTarget" class="fixed inset-0 z-50 flex items-center justify-center p-4">
        <div class="absolute inset-0 bg-slate-900/40" @click="deleteTarget = null" />
        <div class="relative bg-white rounded-2xl shadow-xl w-full max-w-sm p-6">
          <h3 class="text-base font-semibold text-slate-900 mb-2">Delete this account?</h3>
          <p class="text-sm text-slate-500 mb-6">
            <span class="font-medium text-slate-700">{{ deleteTarget.full_name }}</span>
            ({{ deleteTarget.email }}) will be permanently removed, along with their progress and history. This can't be undone.
          </p>
          <div class="flex justify-end gap-3">
            <button @click="deleteTarget = null"
              class="text-sm font-medium text-slate-500 hover:text-slate-700 px-4 py-2 rounded-xl">
              Cancel
            </button>
            <button @click="performDelete" :disabled="deleting"
              class="text-sm font-medium bg-red-500 hover:bg-red-600 disabled:opacity-50 text-white px-4 py-2 rounded-xl transition-colors">
              {{ deleting ? 'Deleting…' : 'Delete account' }}
            </button>
          </div>
        </div>
      </div>
    </Transition>

    <!-- Delete transaction confirmation modal -->
    <Transition name="fade">
      <div v-if="txDeleteTarget" class="fixed inset-0 z-50 flex items-center justify-center p-4">
        <div class="absolute inset-0 bg-slate-900/40" @click="txDeleteTarget = null" />
        <div class="relative bg-white rounded-2xl shadow-xl w-full max-w-sm p-6">
          <h3 class="text-base font-semibold text-slate-900 mb-2">Delete this transaction?</h3>
          <p class="text-sm text-slate-500 mb-6">
            <span class="font-medium text-slate-700">{{ txDeleteTarget.description }}</span>
            ({{ formatAmount(txDeleteTarget.amount_cents, txDeleteTarget.currency) }}, {{ txDeleteTarget.user_email }})
            will be removed from the ledger only — this doesn't touch Stripe or the customer's access.
          </p>
          <div class="flex justify-end gap-3">
            <button @click="txDeleteTarget = null"
              class="text-sm font-medium text-slate-500 hover:text-slate-700 px-4 py-2 rounded-xl">
              Cancel
            </button>
            <button @click="performDeleteTransaction" :disabled="txDeleting"
              class="text-sm font-medium bg-red-500 hover:bg-red-600 disabled:opacity-50 text-white px-4 py-2 rounded-xl transition-colors">
              {{ txDeleting ? 'Deleting…' : 'Delete transaction' }}
            </button>
          </div>
        </div>
      </div>
    </Transition>

    <!-- Delete organisation confirmation modal -->
    <Transition name="fade">
      <div v-if="orgDeleteTarget" class="fixed inset-0 z-50 flex items-center justify-center p-4">
        <div class="absolute inset-0 bg-slate-900/40" @click="orgDeleteTarget = null" />
        <div class="relative bg-white rounded-2xl shadow-xl w-full max-w-sm p-6">
          <h3 class="text-base font-semibold text-slate-900 mb-2">Delete this organisation?</h3>
          <p class="text-sm text-slate-500 mb-6">
            <span class="font-medium text-slate-700">{{ orgDeleteTarget.name }}</span> and its invite list will be
            removed. Students who already accepted keep their access — only the school record is deleted.
          </p>
          <div class="flex justify-end gap-3">
            <button @click="orgDeleteTarget = null"
              class="text-sm font-medium text-slate-500 hover:text-slate-700 px-4 py-2 rounded-xl">
              Cancel
            </button>
            <button @click="performDeleteOrg" :disabled="orgDeleting"
              class="text-sm font-medium bg-red-500 hover:bg-red-600 disabled:opacity-50 text-white px-4 py-2 rounded-xl transition-colors">
              {{ orgDeleting ? 'Deleting…' : 'Delete organisation' }}
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, watch } from 'vue'
import { api } from '@/lib/api'
import Spinner from '@/components/Spinner.vue'
import RichTextEditor from '@/components/RichTextEditor.vue'
import AdminActionButton from '@/components/AdminActionButton.vue'

interface AdminUser {
  id: string
  email: string
  full_name: string
  licence_type: string
  is_admin: boolean
  created_at: string
  plan_code: string | null
  plan_name: string | null
  plan_expires_at: string | null
  custom_module_codes: string[] | null
}

interface PlanListItem {
  code: string
  name: string
}

interface Transaction {
  id: number
  user_email: string
  user_name: string
  plan_name: string | null
  amount_cents: number
  currency: string
  description: string
  created_at: string
}

interface Organisation {
  id: number
  name: string
  contact_name: string | null
  contact_email: string | null
  trial_days: number
  notes: string | null
  created_at: string
  invited_count: number
  accepted_count: number
}

interface Review {
  id: number
  user_name: string
  user_email: string
  module_id: number | null
  module_title: string | null
  rating: number
  comment: string | null
  created_at: string
}

interface OrgInvite {
  id: number
  email: string
  status: 'pending' | 'accepted' | 'revoked'
  invited_at: string
  accepted_at: string | null
  user_id: string | null
  user_name: string | null
  trial_expires_at: string | null
}

const tab = ref<'users' | 'transactions' | 'organisations' | 'questions' | 'knowledge' | 'reviews'>('users')

const users = ref<AdminUser[]>([])
const allPlans = ref<PlanListItem[]>([])
const loading = ref(true)
const search = ref('')
const notice = ref('')
const error = ref('')

const editingId = ref<string | null>(null)
const editForm = reactive({ licenceType: '', planCode: '', isAdmin: false })
const saving = ref(false)

const filteredUsers = computed(() => {
  const q = search.value.trim().toLowerCase()
  if (!q) return users.value
  return users.value.filter(u => u.full_name.toLowerCase().includes(q) || u.email.toLowerCase().includes(q))
})

function flashNotice(msg: string) {
  notice.value = msg
  setTimeout(() => { if (notice.value === msg) notice.value = '' }, 4000)
}

function startEdit(u: AdminUser) {
  editingId.value = u.id
  editForm.licenceType = u.licence_type
  editForm.planCode = u.plan_code ?? allPlans.value[0]?.code ?? ''
  editForm.isAdmin = u.is_admin
  error.value = ''
}

async function save(u: AdminUser) {
  saving.value = true
  error.value = ''
  try {
    await api.patch(`/api/v1/auth/admin/users/${u.id}`, {
      full_name: u.full_name,
      licence_type: editForm.licenceType,
      is_admin: editForm.isAdmin,
    })
    if (editForm.planCode && editForm.planCode !== u.plan_code) {
      await api.post(`/api/v1/auth/admin/users/${u.id}/plan`, { plan_code: editForm.planCode })
    }
    editingId.value = null
    flashNotice(`Updated ${u.full_name}.`)
    await load()
  } catch (e: unknown) {
    error.value = (e as { response?: { data?: { error?: string } } })?.response?.data?.error ?? 'Could not save changes.'
  } finally {
    saving.value = false
  }
}

const deleteTarget = ref<AdminUser | null>(null)
const deleting = ref(false)

function confirmDelete(u: AdminUser) {
  deleteTarget.value = u
  error.value = ''
}

async function performDelete() {
  if (!deleteTarget.value) return
  deleting.value = true
  error.value = ''
  try {
    await api.delete(`/api/v1/auth/admin/users/${deleteTarget.value.id}`)
    flashNotice(`Deleted ${deleteTarget.value.full_name}.`)
    deleteTarget.value = null
    await load()
  } catch (e: unknown) {
    error.value = (e as { response?: { data?: { error?: string } } })?.response?.data?.error ?? 'Could not delete user.'
  } finally {
    deleting.value = false
  }
}

function formatDate(iso: string) {
  return new Date(iso).toLocaleDateString('en-GB', { year: 'numeric', month: 'short', day: 'numeric' })
}

interface ModuleListItem {
  id: number
  code: string
  title: string
}

const allModules = ref<ModuleListItem[]>([])
const customAccessTarget = ref<AdminUser | null>(null)
const customAccessForm = reactive({ moduleCodes: [] as string[], days: 30 })
const customAccessSaving = ref(false)

function openCustomAccess(u: AdminUser) {
  customAccessTarget.value = u
  customAccessForm.moduleCodes = [...(u.custom_module_codes ?? [])]
  customAccessForm.days = 30
  error.value = ''
}

async function grantCustomAccess() {
  if (!customAccessTarget.value) return
  customAccessSaving.value = true
  error.value = ''
  try {
    await api.post(`/api/v1/auth/admin/users/${customAccessTarget.value.id}/custom-access`, {
      module_codes: customAccessForm.moduleCodes,
      days: customAccessForm.days,
    })
    flashNotice(`Granted ${customAccessTarget.value.full_name} access to ${customAccessForm.moduleCodes.join(', ')} for ${customAccessForm.days} days.`)
    customAccessTarget.value = null
    await load()
  } catch (e: unknown) {
    error.value = (e as { response?: { data?: { error?: string } } })?.response?.data?.error ?? 'Could not grant access.'
  } finally {
    customAccessSaving.value = false
  }
}

async function load() {
  loading.value = true
  try {
    const [usersRes, plansRes, modulesRes] = await Promise.all([
      api.get('/api/v1/auth/admin/users'),
      api.get('/api/v1/auth/plans'),
      api.get('/api/v1/content/modules'),
    ])
    users.value = usersRes.data
    allPlans.value = plansRes.data
    allModules.value = modulesRes.data
  } finally {
    loading.value = false
  }
}

onMounted(load)

// Transactions tab — for the monthly myDATA export handed to the accountant.
function monthStart(): string {
  const d = new Date()
  return new Date(d.getFullYear(), d.getMonth(), 1).toISOString().slice(0, 10)
}
function today(): string {
  return new Date().toISOString().slice(0, 10)
}

const transactions = ref<Transaction[]>([])
const txLoading = ref(false)
const txFrom = ref(monthStart())
const txTo = ref(today())
const txDeleteTarget = ref<Transaction | null>(null)
const txDeleting = ref(false)

async function performDeleteTransaction() {
  if (!txDeleteTarget.value) return
  txDeleting.value = true
  try {
    await api.delete(`/api/v1/auth/admin/transactions/${txDeleteTarget.value.id}`)
    transactions.value = transactions.value.filter(t => t.id !== txDeleteTarget.value!.id)
    flashNotice('Transaction deleted.')
    txDeleteTarget.value = null
  } catch (e: unknown) {
    error.value = (e as { response?: { data?: { error?: string } } })?.response?.data?.error ?? 'Could not delete transaction.'
  } finally {
    txDeleting.value = false
  }
}

async function loadTransactions() {
  txLoading.value = true
  try {
    const params: Record<string, string> = {}
    if (txFrom.value) params.from = txFrom.value
    if (txTo.value) params.to = `${txTo.value}T23:59:59Z`
    const res = await api.get('/api/v1/auth/admin/transactions', { params })
    transactions.value = res.data
  } finally {
    txLoading.value = false
  }
}

watch(tab, (t) => {
  if (t === 'transactions' && !transactions.value.length) loadTransactions()
  if (t === 'organisations' && !organisations.value.length) loadOrganisations()
  if (t === 'knowledge' && !knowledgePosts.value.length) loadPosts()
  if (t === 'reviews' && !reviews.value.length) loadReviews()
})

// Reviews tab — platform-wide, for moderation.
const reviews = ref<Review[]>([])
const reviewsLoading = ref(false)
const editingReviewId = ref<number | null>(null)
const reviewEditForm = reactive({ rating: 5, comment: '' })
const reviewEditSaving = ref(false)

async function loadReviews() {
  reviewsLoading.value = true
  try {
    const res = await api.get('/api/v1/content/admin/reviews')
    reviews.value = res.data
  } finally {
    reviewsLoading.value = false
  }
}

function startEditReview(r: Review) {
  editingReviewId.value = r.id
  reviewEditForm.rating = r.rating
  reviewEditForm.comment = r.comment ?? ''
  error.value = ''
}

async function saveReviewEdit(r: Review) {
  reviewEditSaving.value = true
  error.value = ''
  try {
    await api.patch(`/api/v1/content/admin/reviews/${r.id}`, {
      rating: reviewEditForm.rating,
      comment: reviewEditForm.comment,
    })
    editingReviewId.value = null
    flashNotice('Review updated.')
    await loadReviews()
  } catch (e: unknown) {
    error.value = (e as { response?: { data?: { error?: string } } })?.response?.data?.error ?? 'Could not save changes.'
  } finally {
    reviewEditSaving.value = false
  }
}
watch([txFrom, txTo], () => { if (tab.value === 'transactions') loadTransactions() })

// Organisations tab — Part-147 school trials.
const organisations = ref<Organisation[]>([])
const orgsLoading = ref(false)
const orgCreating = ref(false)
const newOrg = reactive({ name: '', contact_email: '', trial_days: 14 })

async function loadOrganisations() {
  orgsLoading.value = true
  try {
    const res = await api.get('/api/v1/auth/admin/organisations')
    organisations.value = res.data
  } finally {
    orgsLoading.value = false
  }
}

async function createOrg() {
  orgCreating.value = true
  error.value = ''
  try {
    await api.post('/api/v1/auth/admin/organisations', {
      name: newOrg.name,
      contact_email: newOrg.contact_email,
      trial_days: newOrg.trial_days || 14,
    })
    newOrg.name = ''
    newOrg.contact_email = ''
    newOrg.trial_days = 14
    flashNotice('Organisation added.')
    await loadOrganisations()
  } catch (e: unknown) {
    error.value = (e as { response?: { data?: { error?: string } } })?.response?.data?.error ?? 'Could not add organisation.'
  } finally {
    orgCreating.value = false
  }
}

const editingOrgId = ref<number | null>(null)
const orgEditForm = reactive({ name: '', contact_name: '', contact_email: '', trial_days: 14 })
const orgEditSaving = ref(false)

function startEditOrg(o: Organisation) {
  editingOrgId.value = o.id
  orgEditForm.name = o.name
  orgEditForm.contact_name = o.contact_name ?? ''
  orgEditForm.contact_email = o.contact_email ?? ''
  orgEditForm.trial_days = o.trial_days
  error.value = ''
}

async function saveOrgEdit(o: Organisation) {
  orgEditSaving.value = true
  error.value = ''
  try {
    await api.patch(`/api/v1/auth/admin/organisations/${o.id}`, {
      name: orgEditForm.name,
      contact_name: orgEditForm.contact_name,
      contact_email: orgEditForm.contact_email,
      trial_days: orgEditForm.trial_days || 14,
    })
    editingOrgId.value = null
    flashNotice(`Updated ${orgEditForm.name}.`)
    await loadOrganisations()
  } catch (e: unknown) {
    error.value = (e as { response?: { data?: { error?: string } } })?.response?.data?.error ?? 'Could not save changes.'
  } finally {
    orgEditSaving.value = false
  }
}

const orgDeleteTarget = ref<Organisation | null>(null)
const orgDeleting = ref(false)

async function performDeleteOrg() {
  if (!orgDeleteTarget.value) return
  orgDeleting.value = true
  try {
    await api.delete(`/api/v1/auth/admin/organisations/${orgDeleteTarget.value.id}`)
    flashNotice(`Deleted ${orgDeleteTarget.value.name}.`)
    orgDeleteTarget.value = null
    await loadOrganisations()
  } catch (e: unknown) {
    error.value = (e as { response?: { data?: { error?: string } } })?.response?.data?.error ?? 'Could not delete organisation.'
  } finally {
    orgDeleting.value = false
  }
}

const orgDetail = ref<{ organisation: Organisation; invites: OrgInvite[] } | null>(null)
const inviteEmailsText = ref('')
const orgInviting = ref(false)

async function openOrg(o: Organisation) {
  const res = await api.get(`/api/v1/auth/admin/organisations/${o.id}`)
  orgDetail.value = res.data
  inviteEmailsText.value = ''
}

async function sendInvites() {
  if (!orgDetail.value) return
  const emails = inviteEmailsText.value.split(/[\n,]/).map(e => e.trim()).filter(Boolean)
  if (!emails.length) return
  orgInviting.value = true
  error.value = ''
  try {
    await api.post(`/api/v1/auth/admin/organisations/${orgDetail.value.organisation.id}/invites`, { emails })
    inviteEmailsText.value = ''
    flashNotice(`Invited ${emails.length} email(s).`)
    await openOrg(orgDetail.value.organisation)
    await loadOrganisations()
  } catch (e: unknown) {
    error.value = (e as { response?: { data?: { error?: string } } })?.response?.data?.error ?? 'Could not send invites.'
  } finally {
    orgInviting.value = false
  }
}

async function revokeInvite(inv: OrgInvite) {
  if (!orgDetail.value) return
  try {
    await api.delete(`/api/v1/auth/admin/organisations/${orgDetail.value.organisation.id}/invites/${inv.id}`)
    await openOrg(orgDetail.value.organisation)
    await loadOrganisations()
  } catch (e: unknown) {
    error.value = (e as { response?: { data?: { error?: string } } })?.response?.data?.error ?? 'Could not revoke invite.'
  }
}

function statusBadge(status: OrgInvite['status']) {
  if (status === 'accepted') return 'bg-green-50 text-green-700 border border-green-200'
  if (status === 'revoked') return 'bg-slate-100 text-slate-500 border border-slate-200'
  return 'bg-amber-50 text-amber-700 border border-amber-200'
}

function formatDateTime(iso: string) {
  return new Date(iso).toLocaleString('en-GB', { year: 'numeric', month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' })
}

function formatAmount(cents: number, currency: string) {
  return new Intl.NumberFormat('en-IE', { style: 'currency', currency }).format(cents / 100)
}

const totalFormatted = computed(() => {
  if (!transactions.value.length) return ''
  const currency = transactions.value[0].currency
  const total = transactions.value.reduce((sum, t) => sum + t.amount_cents, 0)
  return formatAmount(total, currency)
})

function exportCsv() {
  const header = ['Date', 'Customer name', 'Customer email', 'Description', 'Amount', 'Currency']
  const rows = transactions.value.map(t => [
    new Date(t.created_at).toISOString(),
    t.user_name,
    t.user_email,
    t.description,
    (t.amount_cents / 100).toFixed(2),
    t.currency.toUpperCase(),
  ])
  const csv = [header, ...rows]
    .map(row => row.map(cell => `"${String(cell).replace(/"/g, '""')}"`).join(','))
    .join('\n')
  const blob = new Blob([csv], { type: 'text/csv;charset=utf-8;' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `vjet-academy-transactions_${txFrom.value}_${txTo.value}.csv`
  a.click()
  URL.revokeObjectURL(url)
}

// Questions tab — question bank search/edit + bulk CSV import/export.
interface QuestionOption {
  id: string
  text: string
  correct: boolean
}

interface AdminQuestion {
  id: string
  subject_id: number
  subject_code: string
  module_code: string
  text: string
  options: QuestionOption[]
  explanation: string | null
  licence_types: string[]
}

const questionSearch = ref('')
const questionResults = ref<AdminQuestion[]>([])
const questionSearching = ref(false)
const questionSearched = ref(false)

async function searchQuestions() {
  if (questionSearch.value.trim().length < 3) return
  questionSearching.value = true
  error.value = ''
  try {
    const res = await api.get('/api/v1/content/admin/questions/search', { params: { q: questionSearch.value.trim() } })
    questionResults.value = res.data
    questionSearched.value = true
    editingQuestionId.value = null
  } catch (e: unknown) {
    error.value = (e as { response?: { data?: { error?: string } } })?.response?.data?.error ?? 'Search failed.'
  } finally {
    questionSearching.value = false
  }
}

let questionSearchDebounce: ReturnType<typeof setTimeout> | null = null
watch(questionSearch, (value) => {
  if (questionSearchDebounce) clearTimeout(questionSearchDebounce)
  const trimmed = value.trim()
  if (trimmed.length === 0) {
    questionResults.value = []
    questionSearched.value = false
    editingQuestionId.value = null
    return
  }
  if (trimmed.length < 3) return
  questionSearchDebounce = setTimeout(searchQuestions, 350)
})

const editingQuestionId = ref<string | null>(null)
const questionEditForm = reactive<{ text: string; options: { text: string; correct: boolean }[]; explanation: string }>({
  text: '', options: [], explanation: '',
})
const questionSaving = ref(false)

function startEditQuestion(q: AdminQuestion) {
  editingQuestionId.value = q.id
  questionEditForm.text = q.text
  questionEditForm.options = q.options.map(o => ({ text: o.text, correct: o.correct }))
  questionEditForm.explanation = q.explanation ?? ''
  error.value = ''
}

async function saveQuestion(q: AdminQuestion) {
  questionSaving.value = true
  error.value = ''
  try {
    await api.patch(`/api/v1/content/admin/questions/${q.id}`, {
      text: questionEditForm.text,
      options: questionEditForm.options,
      explanation: questionEditForm.explanation,
      licence_types: q.licence_types,
    })
    flashNotice('Question updated.')
    editingQuestionId.value = null
    await searchQuestions()
  } catch (e: unknown) {
    error.value = (e as { response?: { data?: { error?: string } } })?.response?.data?.error ?? 'Could not save question.'
  } finally {
    questionSaving.value = false
  }
}

interface ModuleSubject {
  id: number
  code: string
  title: string
}

const newQuestionModuleId = ref<number | ''>('')
const newQuestionModuleLicenceTypes = ref<string[]>([])
const newQuestionSubjects = ref<ModuleSubject[]>([])
const newQuestionForm = reactive<{ subjectId: number | ''; text: string; options: { text: string; correct: boolean }[]; explanation: string }>({
  subjectId: '', text: '', options: [{ text: '', correct: true }, { text: '', correct: false }], explanation: '',
})
const newQuestionSaving = ref(false)

const canCreateQuestion = computed(() => {
  const filledOptions = newQuestionForm.options.filter(o => o.text.trim())
  return !!newQuestionForm.subjectId
    && newQuestionForm.text.trim().length > 0
    && filledOptions.length >= 2
    && newQuestionForm.options.some(o => o.correct && o.text.trim())
})

async function loadNewQuestionSubjects() {
  newQuestionSubjects.value = []
  newQuestionForm.subjectId = ''
  if (!newQuestionModuleId.value) return
  const res = await api.get(`/api/v1/content/modules/${newQuestionModuleId.value}`)
  newQuestionSubjects.value = res.data.subjects
  newQuestionModuleLicenceTypes.value = res.data.licence_types
}

async function createQuestion() {
  if (!canCreateQuestion.value) return
  newQuestionSaving.value = true
  error.value = ''
  try {
    const options = newQuestionForm.options.filter(o => o.text.trim())
    await api.post(`/api/v1/content/admin/subjects/${newQuestionForm.subjectId}/questions`, {
      text: newQuestionForm.text,
      options,
      explanation: newQuestionForm.explanation,
      licence_types: newQuestionModuleLicenceTypes.value,
    })
    flashNotice('Question added.')
    newQuestionForm.text = ''
    newQuestionForm.options = [{ text: '', correct: true }, { text: '', correct: false }]
    newQuestionForm.explanation = ''
  } catch (e: unknown) {
    error.value = (e as { response?: { data?: { error?: string } } })?.response?.data?.error ?? 'Could not add question.'
  } finally {
    newQuestionSaving.value = false
  }
}

interface ImportPreviewRow {
  row: number
  id?: string
  action: 'create' | 'update'
  text: string
}

interface ImportResult {
  dry_run: boolean
  created: number
  updated: number
  errors: string[]
  preview: ImportPreviewRow[]
}

const bulkModuleId = ref<number | ''>('')
const csvDownloading = ref(false)
const csvPendingFile = ref<File | null>(null)
const csvPreview = ref<ImportResult | null>(null)
const csvPreviewLoading = ref(false)
const csvConfirming = ref(false)
const csvImportResult = ref<ImportResult | null>(null)
const csvFileInput = ref<HTMLInputElement | null>(null)

const PREVIEW_PAGE_SIZE = 20
const previewPage = ref(1)
const previewTotalPages = computed(() => Math.max(1, Math.ceil((csvPreview.value?.preview.length ?? 0) / PREVIEW_PAGE_SIZE)))
const pagedPreview = computed(() => {
  const start = (previewPage.value - 1) * PREVIEW_PAGE_SIZE
  return csvPreview.value?.preview.slice(start, start + PREVIEW_PAGE_SIZE) ?? []
})

async function downloadQuestionsCsv() {
  csvDownloading.value = true
  error.value = ''
  try {
    const params = bulkModuleId.value ? { module_id: bulkModuleId.value } : {}
    const res = await api.get('/api/v1/content/admin/questions/export', { params, responseType: 'blob' })
    const url = URL.createObjectURL(res.data as Blob)
    const selectedModule = allModules.value.find(m => m.id === bulkModuleId.value)
    const a = document.createElement('a')
    a.href = url
    a.download = selectedModule ? `${selectedModule.code}.csv` : 'questions-all-modules.csv'
    a.click()
    URL.revokeObjectURL(url)
  } catch (e: unknown) {
    error.value = (e as { response?: { data?: { error?: string } } })?.response?.data?.error ?? 'Could not download CSV.'
  } finally {
    csvDownloading.value = false
  }
}

// Upload is two steps: a dry run first (validates every row — wrong
// headers, missing options, an unknown module/subject code — without
// writing anything), then an explicit confirm that re-sends the same file
// for real. This is the safety net against uploading the wrong file.
async function uploadQuestionsCsv(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  csvFileInput.value = input
  csvPendingFile.value = file
  csvPreview.value = null
  csvImportResult.value = null
  csvPreviewLoading.value = true
  error.value = ''
  try {
    const formData = new FormData()
    formData.append('file', file)
    const res = await api.post('/api/v1/content/admin/questions/import?dry_run=true', formData)
    csvPreview.value = res.data
    previewPage.value = 1
  } catch (e2: unknown) {
    error.value = (e2 as { response?: { data?: { error?: string } } })?.response?.data?.error ?? 'Could not read this file.'
    cancelImport()
  } finally {
    csvPreviewLoading.value = false
  }
}

function cancelImport() {
  csvPendingFile.value = null
  csvPreview.value = null
  if (csvFileInput.value) csvFileInput.value.value = ''
}

async function confirmImport() {
  if (!csvPendingFile.value) return
  csvConfirming.value = true
  error.value = ''
  try {
    const formData = new FormData()
    formData.append('file', csvPendingFile.value)
    const res = await api.post('/api/v1/content/admin/questions/import', formData)
    csvImportResult.value = res.data
    flashNotice(`Imported: ${res.data.created} created, ${res.data.updated} updated.`)
    cancelImport()
  } catch (e2: unknown) {
    error.value = (e2 as { response?: { data?: { error?: string } } })?.response?.data?.error ?? 'Import failed.'
  } finally {
    csvConfirming.value = false
  }
}

// Knowledge Hub tab — public articles, organized into 4 fixed categories.
interface KnowledgePost {
  id: number
  title: string
  category: string
  content: string
  published: boolean
  created_at: string
}

const knowledgeCategories = [
  { code: 'engineering_fundamentals', label: 'Engineering Fundamentals' },
  { code: 'aircraft_systems', label: 'Aircraft Systems Explained' },
  { code: 'maintenance_insights', label: 'Maintenance Insights' },
  { code: 'technical_articles', label: 'Technical Articles' },
]

const knowledgePosts = ref<KnowledgePost[]>([])
const postsLoading = ref(false)
const editingPostId = ref<number | null>(null)
const postForm = reactive({ title: '', category: knowledgeCategories[0].code, content: '', published: true })
const postSaving = ref(false)

async function loadPosts() {
  postsLoading.value = true
  try {
    const res = await api.get('/api/v1/content/admin/knowledge-hub')
    knowledgePosts.value = res.data
  } finally {
    postsLoading.value = false
  }
}

function startEditPost(p: KnowledgePost) {
  editingPostId.value = p.id
  postForm.title = p.title
  postForm.category = p.category
  postForm.content = p.content
  postForm.published = p.published
  error.value = ''
}

function cancelEditPost() {
  editingPostId.value = null
  postForm.title = ''
  postForm.category = knowledgeCategories[0].code
  postForm.content = ''
  postForm.published = true
}

async function savePost() {
  postSaving.value = true
  error.value = ''
  try {
    const body = { title: postForm.title, category: postForm.category, content: postForm.content, published: postForm.published }
    if (editingPostId.value) {
      await api.patch(`/api/v1/content/admin/knowledge-hub/${editingPostId.value}`, body)
      flashNotice('Article updated.')
    } else {
      await api.post('/api/v1/content/admin/knowledge-hub', body)
      flashNotice('Article added.')
    }
    cancelEditPost()
    await loadPosts()
  } catch (e: unknown) {
    error.value = (e as { response?: { data?: { error?: string } } })?.response?.data?.error ?? 'Could not save article.'
  } finally {
    postSaving.value = false
  }
}

const postDeleteTarget = ref<KnowledgePost | null>(null)
const postDeleting = ref(false)

async function performDeletePost() {
  if (!postDeleteTarget.value) return
  postDeleting.value = true
  try {
    await api.delete(`/api/v1/content/admin/knowledge-hub/${postDeleteTarget.value.id}`)
    flashNotice(`Deleted "${postDeleteTarget.value.title}".`)
    postDeleteTarget.value = null
    await loadPosts()
  } catch (e: unknown) {
    error.value = (e as { response?: { data?: { error?: string } } })?.response?.data?.error ?? 'Could not delete article.'
  } finally {
    postDeleting.value = false
  }
}
</script>

<style>
.fade-enter-active, .fade-leave-active { transition: opacity 0.15s ease; }
.fade-enter-from, .fade-leave-to { opacity: 0; }
</style>
