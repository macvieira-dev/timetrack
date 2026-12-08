// frontend/app.js
// Frontend sem bundler: ES modules servidos direto pelo WebView2.
// Os bindings em ./wailsjs sao regenerados pelo `wails build` / `wails dev`.
import {
  ExportReportCSV,
  GetConfig,
  GetRecoveryInfo,
  GetReport,
  GetState,
  Pause,
  ResolveRecovery,
  SelectTask,
} from './wailsjs/go/main/App.js'
import { EventsOn } from './wailsjs/runtime/runtime.js'

const $ = (id) => document.getElementById(id)

let config = { tasks: [] }
let state = { current: null, todaySeconds: {} }
let lastReport = null
const cards = new Map() // taskId -> { root, info, pause }

// ---------- formatacao ----------

const pad = (n) => String(n).padStart(2, '0')

function formatHMS(total) {
  const h = Math.floor(total / 3600)
  const m = Math.floor((total % 3600) / 60)
  const s = Math.floor(total % 60)
  return `${pad(h)}:${pad(m)}:${pad(s)}`
}

function formatHoursMinutes(total) {
  return `${Math.floor(total / 3600)}h${Math.floor((total % 3600) / 60)}m`
}

function today() {
  const d = new Date()
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
}

function el(tag, className, text) {
  const node = document.createElement(tag)
  if (className) node.className = className
  if (text !== undefined) node.textContent = text
  return node
}

// ---------- aba Timetrack ----------

// Cards criados uma vez; o tick de 1s so atualiza texto/classe, sem recriar
// DOM (recriar a cada segundo perderia cliques em andamento).
function buildTaskList() {
  const list = $('task-list')
  list.replaceChildren()
  cards.clear()
  for (const task of config.tasks) {
    const root = el('div', 'task-card')
    const dot = el('span', 'task-card__dot')
    dot.style.backgroundColor = task.color
    const info = el('span', 'task-card__today')
    const pause = el('button', 'task-card__pause', '⏸')
    pause.setAttribute('aria-label', 'Pausar')
    pause.addEventListener('click', (e) => {
      e.stopPropagation()
      onCardClick(task.id)
    })
    root.append(dot, el('span', 'task-card__name', task.name), info, pause)
    root.addEventListener('click', () => onCardClick(task.id))
    list.append(root)
    cards.set(task.id, { root, info, pause })
  }
  renderTaskList()
}

function isActive(taskID) {
  return state.current?.status === 'running' && state.current.taskId === taskID
}

function renderTaskList() {
  const now = Date.now()
  for (const [taskID, card] of cards) {
    const active = isActive(taskID)
    const today = state.todaySeconds[taskID] ?? 0
    card.root.classList.toggle('task-card--active', active)
    card.pause.hidden = !active
    if (active) {
      // todaySeconds da tarefa ativa vem do backend sem o que a sessao atual
      // ja flushou (ver Service.Snapshot); somar o elapsed completo da sessao
      // da o total do dia ao vivo, sem duplicar.
      const live = Math.max(0, Math.floor((now - Date.parse(state.current.startTime)) / 1000))
      card.info.className = 'task-card__timer'
      card.info.textContent = formatHMS(today + live)
    } else {
      card.info.className = 'task-card__today'
      card.info.textContent = `Hoje ${formatHMS(today)}`
    }
  }
}

async function refreshState() {
  state = await GetState()
  renderTaskList()
}

async function onCardClick(taskID) {
  if (isActive(taskID)) await Pause()
  else await SelectTask(taskID)
  await refreshState()
}

// ---------- abas ----------

function showTab(name) {
  for (const btn of document.querySelectorAll('.tabs__btn')) {
    const on = btn.dataset.tab === name
    btn.classList.toggle('tabs__btn--active', on)
    btn.setAttribute('aria-selected', String(on))
  }
  $('tab-timer').hidden = name !== 'timer'
  $('tab-report').hidden = name !== 'report'
}

// ---------- aba Relatorio ----------

function colorOf(taskID) {
  return config.tasks.find((t) => t.id === taskID)?.color ?? '#64748b'
}

function renderReport(report) {
  const box = $('report-result')
  box.replaceChildren()
  const totals = report.totals ?? []

  if (totals.length === 0) {
    box.append(el('p', 'report-card__empty', 'Nenhum tempo registrado no período.'))
  } else {
    const table = el('table', 'report-view__table')
    const tbody = el('tbody')
    for (const t of totals) {
      const pct = report.totalSeconds > 0 ? (t.seconds / report.totalSeconds) * 100 : 0
      const color = colorOf(t.taskId)

      const name = el('div', 'report-row__name')
      const dot = el('span', 'task-card__dot')
      dot.style.backgroundColor = color
      name.append(dot, document.createTextNode(t.name))

      const bar = el('div', 'report-row__bar')
      const fill = el('span')
      fill.style.width = `${pct}%`
      fill.style.backgroundColor = color
      bar.append(fill)

      const nameCell = el('td')
      nameCell.append(name, bar)
      const tr = el('tr')
      tr.append(nameCell, el('td', 'report-row__value', formatHoursMinutes(t.seconds)))
      tbody.append(tr)
    }
    table.append(tbody)
    box.append(table)
  }

  const total = el('div', 'report-card__total')
  total.append(el('span', '', 'TOTAL'), el('span', '', formatHoursMinutes(report.totalSeconds)))
  box.append(total)
  box.hidden = false
}

async function withBusy(button, busyText, fn) {
  const original = button.textContent
  button.disabled = true
  button.textContent = busyText
  try {
    await fn()
  } finally {
    button.textContent = original
    button.disabled = false
  }
}

function setupReport() {
  $('report-from').value = today()
  $('report-to').value = today()

  $('report-generate').addEventListener('click', (e) =>
    withBusy(e.currentTarget, 'Gerando…', async () => {
      lastReport = await GetReport($('report-from').value, $('report-to').value)
      renderReport(lastReport)
      $('report-export').disabled = false
    })
  )

  $('report-export').addEventListener('click', (e) =>
    withBusy(e.currentTarget, 'Exportando…', () => ExportReportCSV($('report-from').value, $('report-to').value))
  )
}

// ---------- recuperacao de interrupcao ----------

// Enquanto a recuperacao nao for resolvida, o dialogo e a UNICA coisa
// interativa: a lista fica oculta para nenhum clique em card bancar o gap
// da interrupcao por fora de "Continuar"/"Descartar periodo".
function showRecovery(rec) {
  const name = config.tasks.find((t) => t.id === rec.taskId)?.name ?? rec.taskId
  $('recovery-task').textContent = name
  $('recovery').hidden = false
  $('shell').hidden = true
}

async function resolveRecovery(discard) {
  await ResolveRecovery(discard)
  $('recovery').hidden = true
  $('shell').hidden = false
  await refreshState()
}

// ---------- boot ----------

async function main() {
  const [cfg, st, rec] = await Promise.all([GetConfig(), GetState(), GetRecoveryInfo()])
  config = cfg
  state = st

  buildTaskList()
  setupReport()

  for (const btn of document.querySelectorAll('.tabs__btn')) {
    btn.addEventListener('click', () => showTab(btn.dataset.tab))
  }
  $('recovery-continue').addEventListener('click', () => resolveRecovery(false))
  $('recovery-discard').addEventListener('click', () => resolveRecovery(true))

  EventsOn('state-updated', (payload) => {
    state = payload
    renderTaskList()
  })
  setInterval(renderTaskList, 1000)

  if (rec.interrupted) showRecovery(rec)
  else $('shell').hidden = false
}

main()
