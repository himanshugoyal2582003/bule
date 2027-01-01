<template>
  <div class="container">
    <header class="header">
      <div>
        <div class="eyebrow">BLUE · CAMPUS LOST & FOUND</div>
        <h1>Lost & Found, Reinvented</h1>
        <p class="subtitle">Report in under 30 seconds. Smart synonym matching reunites items before lunch.</p>
      </div>
      <div class="stats-row" v-if="insights">
        <div class="stat-pill">
          <span class="stat-val">{{ insights.totalReports }}</span>
          <span class="stat-lbl">Reports</span>
        </div>
        <div class="stat-pill">
          <span class="stat-val" style="color: var(--green)">{{ insights.reunitedCount }}</span>
          <span class="stat-lbl">Reunited</span>
        </div>
        <div class="stat-pill" v-if="insights.topHotspots?.length">
          <span class="stat-val" style="font-size: 15px">{{ insights.topHotspots[0].name }}</span>
          <span class="stat-lbl">#1 Hotspot ({{ insights.topHotspots[0].count }})</span>
        </div>
      </div>
    </header>

    <div class="main-grid">
      <!-- Left: 30-Second Report Form -->
      <section class="card">
        <h2 style="margin-top: 0">Report an Item (30s)</h2>
        <div class="toggle-group">
          <button
            class="toggle-btn"
            :class="{ active: form.type === 'lost' }"
            @click="form.type = 'lost'"
            type="button"
          >I Lost Something</button>
          <button
            class="toggle-btn"
            :class="{ active: form.type === 'found' }"
            @click="form.type = 'found'"
            type="button"
          >I Found Something</button>
        </div>

        <form @submit.prevent="submitReport" class="form-stack">
          <div class="field">
            <label>Item *</label>
            <input v-model="form.item" placeholder="e.g. Water Bottle, Grey Hoodie, ID Card" required />
            <div class="chips">
              <button type="button" class="chip" v-for="q in quickItems" :key="q" @click="form.item = q">{{ q }}</button>
            </div>
          </div>

          <div class="row-2">
            <div class="field">
              <label>Colour</label>
              <input v-model="form.colour" placeholder="e.g. Navy, Grey, Black" />
            </div>
            <div class="field">
              <label>Brand</label>
              <input v-model="form.brand" placeholder="e.g. Milton, Nike, Apple" />
            </div>
          </div>

          <div class="row-2">
            <div class="field">
              <label>Place / Hotspot *</label>
              <input v-model="form.place" placeholder="e.g. Main Library" required />
              <div class="chips">
                <button type="button" class="chip" v-for="p in quickPlaces" :key="p" @click="form.place = p">{{ p }}</button>
              </div>
            </div>
            <div class="field">
              <label>When</label>
              <input v-model="form.time" placeholder="e.g. Yesterday 4 pm" />
            </div>
          </div>

          <div class="field">
            <label>Description</label>
            <textarea v-model="form.description" rows="2" placeholder="Stickers, lanyard colour, pocket contents..."></textarea>
          </div>

          <div class="field">
            <label>Contact (email or desk)</label>
            <input v-model="form.contact" placeholder="e.g. student@campus.edu" />
          </div>

          <button class="btn btn-primary" type="submit" :disabled="submitting" style="width: 100%; padding: 12px">
            {{ submitting ? 'Searching for matches...' : `Submit ${form.type.toUpperCase()} Report & Find Matches` }}
          </button>
        </form>

        <!-- Instant Matches Panel -->
        <div v-if="activeReport" class="matches-box">
          <div class="matches-head">
            <h3>Likely Matches for "{{ activeReport.colour }} {{ activeReport.item }}"</h3>
            <span class="badge badge-found">{{ matches.length }} found</span>
          </div>
          <div v-if="matches.length === 0" class="empty-note">
            No close matches yet—your report is live in the feed!
          </div>
          <div v-for="m in matches" :key="m.report.id" class="match-card">
            <div class="match-top">
              <div>
                <strong>{{ m.report.colour }} {{ m.report.item }}</strong>
                <span class="muted"> · {{ m.report.brand || 'Unbranded' }}</span>
              </div>
              <span class="badge badge-score">{{ m.score }}% match</span>
            </div>
            <div class="muted small">{{ m.report.place }} · {{ m.report.time }}</div>
            <p class="small" style="margin: 6px 0">{{ m.report.description }}</p>
            <div class="chips" style="margin-bottom: 8px">
              <span v-for="r in m.reasons" :key="r" class="reason-tag">{{ r }}</span>
            </div>
            <button
              v-if="m.report.status !== 'reunited'"
              class="btn btn-success"
              style="padding: 6px 12px; font-size: 12px"
              @click="markReunited(activeReport.id, m.report.id)"
            >Mark Reunited</button>
          </div>
        </div>
      </section>

      <!-- Right: Insights + Hotspot Map + Live Feed -->
      <section class="right-col">
        <!-- Data Insights & Interactive Campus Hotspot Map -->
        <div class="card" v-if="insights">
          <div class="section-head">
            <h2 style="margin: 0">Campus Hotspot Map & Insights</h2>
            <button v-if="selectedPlace" class="btn btn-ghost" style="padding: 5px 10px; font-size: 12px" @click="selectedPlace = ''; loadReports()">
              Clear Hotspot ({{ selectedPlace }})
            </button>
          </div>

          <div class="insights-split">
            <div>
              <div class="label-sm">Top 3 Most-Lost Items</div>
              <div v-for="(it, idx) in insights.topLostItems" :key="it.name" class="bar-row">
                <span>{{ idx + 1 }}. {{ it.name }}</span>
                <strong>{{ it.count }}</strong>
              </div>
            </div>
            <div>
              <div class="label-sm">Top 3 Hotspots (Click to filter)</div>
              <div class="hotspot-grid">
                <button
                  v-for="hs in insights.allHotspots"
                  :key="hs.name"
                  class="hotspot-node"
                  :class="{ selected: selectedPlace === hs.name }"
                  @click="filterByHotspot(hs.name)"
                >
                  <span class="hs-name">{{ hs.name }}</span>
                  <span class="hs-count">{{ hs.count }}</span>
                </button>
              </div>
            </div>
          </div>
        </div>

        <!-- Live Reports Feed -->
        <div class="card">
          <div class="section-head">
            <h2 style="margin: 0">Live Reports</h2>
            <div class="filter-tabs">
              <button class="tab" :class="{ active: filterType === '' }" @click="filterType = ''; loadReports()">All</button>
              <button class="tab" :class="{ active: filterType === 'lost' }" @click="filterType = 'lost'; loadReports()">Lost</button>
              <button class="tab" :class="{ active: filterType === 'found' }" @click="filterType = 'found'; loadReports()">Found</button>
            </div>
          </div>

          <input
            v-model="searchQuery"
            @input="loadReports"
            placeholder="Search items, colours, brands, places..."
            class="search-input"
          />

          <div class="feed-list">
            <div v-for="rep in reports" :key="rep.id" class="feed-item">
              <div class="feed-top">
                <div>
                  <span class="badge" :class="rep.status === 'reunited' ? 'badge-reunited' : (rep.type === 'lost' ? 'badge-lost' : 'badge-found')">
                    {{ rep.status === 'reunited' ? 'REUNITED' : rep.type.toUpperCase() }}
                  </span>
                  <strong style="margin-left: 8px">{{ rep.colour }} {{ rep.item }}</strong>
                  <span class="muted" v-if="rep.brand"> · {{ rep.brand }}</span>
                </div>
                <div class="feed-actions">
                  <button class="btn btn-ghost" style="padding: 5px 10px; font-size: 12px" @click="inspectMatches(rep)">Matches</button>
                  <button
                    v-if="rep.status !== 'reunited'"
                    class="btn btn-success"
                    style="padding: 5px 10px; font-size: 12px"
                    @click="markReunited(rep.id, '')"
                  >Reunite</button>
                </div>
              </div>
              <div class="muted small" style="margin-top: 4px">{{ rep.place }} · {{ rep.time }}</div>
              <div class="small" v-if="rep.description" style="margin-top: 4px">{{ rep.description }}</div>
            </div>
          </div>
        </div>
      </section>
    </div>

    <!-- Gemini AI Chat Widget -->
    <button class="chat-fab" @click="chatOpen = !chatOpen" type="button">
      {{ chatOpen ? '✕ Close' : '✨ Ask Gemini' }}
    </button>
    <div v-if="chatOpen" class="chat-drawer card">
      <div class="chat-head">
        <strong>✨ Gemini Lost & Found Assistant</strong>
      </div>
      <div class="chat-msgs">
        <div v-for="(m, idx) in chatMessages" :key="idx" :class="['chat-msg', m.role]">
          {{ m.text }}
        </div>
        <div v-if="chatLoading" class="chat-msg ai">Thinking...</div>
      </div>
      <div class="chips" style="margin-bottom: 8px">
        <button type="button" class="chip" @click="sendChat('Where are most water bottles lost?')">Top hotspot?</button>
        <button type="button" class="chip" @click="sendChat('How does navy match blue?')">How matching works?</button>
      </div>
      <form @submit.prevent="sendChat()" class="chat-form">
        <input v-model="chatInput" placeholder="Ask Gemini..." />
        <button class="btn btn-primary" type="submit" :disabled="chatLoading">Send</button>
      </form>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'

const API = import.meta.env.VITE_API_URL || 'http://localhost:3001'

const quickItems = ['Water Bottle', 'ID Card', 'Charger', 'Grey Hoodie', 'Earbuds']
const quickPlaces = ['Main Library', 'Central Canteen', 'Block A Lecture Hall']

const form = ref({
  type: 'lost',
  item: '',
  colour: '',
  brand: '',
  place: '',
  time: 'Today',
  description: '',
  contact: ''
})

const submitting = ref(false)
const activeReport = ref(null)
const matches = ref([])
const reports = ref([])
const insights = ref(null)
const filterType = ref('')
const searchQuery = ref('')
const selectedPlace = ref('')
const chatOpen = ref(false)
const chatInput = ref('')
const chatLoading = ref(false)
const chatMessages = ref([{ role: 'ai', text: 'Hi! Ask me about campus hotspots, lost items, or matching.' }])

async function sendChat(preset) {
  const msg = (preset || chatInput.value).trim()
  if (!msg) return
  chatInput.value = ''
  chatMessages.value.push({ role: 'user', text: msg })
  chatLoading.value = true
  try {
    const res = await fetch(`${API}/api/chat`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ message: msg })
    })
    const data = await res.json()
    chatMessages.value.push({ role: 'ai', text: data.reply || data.error || 'No response.' })
  } catch {
    chatMessages.value.push({ role: 'ai', text: 'Backend unreachable. Connect your Render API URL.' })
  } finally {
    chatLoading.value = false
  }
}

async function loadInsights() {
  const res = await fetch(`${API}/api/insights`)
  insights.value = await res.json()
}

async function loadReports() {
  const params = new URLSearchParams()
  if (filterType.value) params.set('type', filterType.value)
  const q = selectedPlace.value || searchQuery.value
  if (q) params.set('q', q)
  const res = await fetch(`${API}/api/reports?${params.toString()}`)
  reports.value = await res.json()
}

async function submitReport() {
  submitting.value = true
  try {
    const res = await fetch(`${API}/api/reports`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(form.value)
    })
    const data = await res.json()
    activeReport.value = data.report
    matches.value = data.matches || []
    await Promise.all([loadReports(), loadInsights()])
  } finally {
    submitting.value = false
  }
}

async function inspectMatches(rep) {
  const res = await fetch(`${API}/api/reports/${rep.id}/matches`)
  const data = await res.json()
  activeReport.value = data.report
  matches.value = data.matches || []
}

async function markReunited(reportId, matchedWith) {
  await fetch(`${API}/api/reports/${reportId}/reunite`, {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ matchedWith })
  })
  if (activeReport.value?.id === reportId) {
    matches.value = matches.value.filter(m => m.report.id !== matchedWith)
  }
  await Promise.all([loadReports(), loadInsights()])
}

function filterByHotspot(place) {
  selectedPlace.value = selectedPlace.value === place ? '' : place
  loadReports()
}

onMounted(() => {
  loadInsights()
  loadReports()
})
</script>

<style scoped>
.header {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: 16px;
  margin-bottom: 24px;
}
.eyebrow { font-size: 12px; font-weight: 700; letter-spacing: 0.08em; color: var(--blue); }
h1 { margin: 4px 0; font-size: 28px; }
.subtitle { margin: 0; color: var(--muted); font-size: 14px; }
.stats-row { display: flex; gap: 12px; flex-wrap: wrap; }
.stat-pill {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 12px;
  padding: 10px 16px;
  display: flex;
  flex-direction: column;
}
.stat-val { font-size: 20px; font-weight: 700; }
.stat-lbl { font-size: 11px; color: var(--muted); text-transform: uppercase; }

.main-grid {
  display: grid;
  grid-template-columns: 420px 1fr;
  gap: 20px;
  align-items: start;
}
@media (max-width: 920px) {
  .main-grid { grid-template-columns: 1fr; }
}

.toggle-group {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px;
  margin-bottom: 14px;
}
.toggle-btn {
  padding: 10px;
  border-radius: 10px;
  border: 1px solid var(--border);
  background: #f8fafc;
  font-weight: 600;
  cursor: pointer;
}
.toggle-btn.active {
  background: var(--blue);
  color: #fff;
  border-color: var(--blue);
}

.form-stack { display: flex; flex-direction: column; gap: 12px; }
.row-2 { display: grid; grid-template-columns: 1fr 1fr; gap: 10px; }
.field label { display: block; font-size: 12px; font-weight: 600; margin-bottom: 4px; color: var(--muted); }
.field input, .field textarea, .search-input {
  width: 100%;
  padding: 9px 11px;
  border: 1px solid var(--border);
  border-radius: 9px;
  font-size: 14px;
  font-family: inherit;
}

.chips { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 6px; }
.chip {
  background: #eff6ff;
  color: #1d4ed8;
  border: 1px solid #bfdbfe;
  border-radius: 999px;
  padding: 3px 9px;
  font-size: 11px;
  cursor: pointer;
}
.reason-tag {
  background: #f1f5f9;
  color: #334155;
  border-radius: 6px;
  padding: 2px 7px;
  font-size: 11px;
}

.matches-box { margin-top: 20px; border-top: 1px solid var(--border); padding-top: 16px; }
.matches-head { display: flex; justify-content: space-between; align-items: center; margin-bottom: 10px; }
.matches-head h3 { margin: 0; font-size: 15px; }
.match-card {
  border: 1px solid #bfdbfe;
  background: #f8fbff;
  border-radius: 12px;
  padding: 12px;
  margin-bottom: 10px;
}
.match-top { display: flex; justify-content: space-between; align-items: center; }

.right-col { display: flex; flex-direction: column; gap: 20px; }
.section-head { display: flex; justify-content: space-between; align-items: center; margin-bottom: 12px; gap: 10px; flex-wrap: wrap; }
.insights-split { display: grid; grid-template-columns: 220px 1fr; gap: 16px; }
@media (max-width: 640px) { .insights-split { grid-template-columns: 1fr; } }
.label-sm { font-size: 11px; font-weight: 700; text-transform: uppercase; color: var(--muted); margin-bottom: 8px; }
.bar-row {
  display: flex; justify-content: space-between;
  padding: 7px 10px; background: #f8fafc; border-radius: 8px; margin-bottom: 6px; font-size: 13px;
}
.hotspot-grid { display: flex; flex-wrap: wrap; gap: 8px; }
.hotspot-node {
  display: flex; align-items: center; gap: 8px;
  padding: 7px 11px; border-radius: 10px; border: 1px solid var(--border);
  background: #f8fafc; cursor: pointer; font-size: 12px;
}
.hotspot-node.selected { background: var(--blue); color: #fff; border-color: var(--blue); }
.hs-count { font-weight: 700; background: rgba(0,0,0,0.08); padding: 1px 6px; border-radius: 999px; }

.filter-tabs { display: flex; gap: 6px; }
.tab {
  padding: 6px 12px; border-radius: 8px; border: 1px solid var(--border);
  background: #fff; cursor: pointer; font-size: 13px; font-weight: 600;
}
.tab.active { background: var(--ink); color: #fff; border-color: var(--ink); }
.search-input { margin-bottom: 12px; }
.feed-list { display: flex; flex-direction: column; gap: 10px; max-height: 520px; overflow-y: auto; }
.feed-item { border: 1px solid var(--border); border-radius: 12px; padding: 12px; }
.feed-top { display: flex; justify-content: space-between; align-items: center; gap: 8px; flex-wrap: wrap; }
.feed-actions { display: flex; gap: 6px; }
.muted { color: var(--muted); }
.small { font-size: 12px; }
.empty-note { color: var(--muted); font-size: 13px; padding: 8px 0; }
.chat-fab { position: fixed; right: 22px; bottom: 22px; z-index: 50; border: none; border-radius: 999px; padding: 12px 18px; background: var(--blue); color: #fff; font-weight: 700; cursor: pointer; box-shadow: 0 8px 24px rgba(37,99,235,0.35); }
.chat-drawer { position: fixed; right: 22px; bottom: 76px; width: 340px; max-width: calc(100vw - 44px); z-index: 50; display: flex; flex-direction: column; gap: 10px; }
.chat-head { font-size: 14px; border-bottom: 1px solid var(--border); padding-bottom: 8px; }
.chat-msgs { max-height: 240px; overflow-y: auto; display: flex; flex-direction: column; gap: 8px; }
.chat-msg { padding: 8px 11px; border-radius: 10px; font-size: 13px; white-space: pre-wrap; }
.chat-msg.user { background: var(--blue); color: #fff; align-self: flex-end; }
.chat-msg.ai { background: #f1f5f9; color: var(--ink); align-self: flex-start; }
.chat-form { display: flex; gap: 6px; }
.chat-form input { flex: 1; padding: 8px 10px; border: 1px solid var(--border); border-radius: 9px; font-size: 13px; }
</style>
