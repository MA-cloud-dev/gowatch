import type {
  Alert,
  AlertEvent,
  AuthUser,
  DashboardOverview,
  JobStats,
  MetricsSnapshot,
  OverviewStats,
  RuntimeJobs,
  RuntimeTarget,
  ServiceDashboard,
  SystemStatus,
  Target,
  TargetSeries,
} from './types'

type QueryParams = Record<string, string | number | boolean | undefined>

let csrfToken = ''
let unauthorizedHandler: (() => void) | undefined

export function setCSRFToken(token?: string) {
  csrfToken = token ?? ''
}

export function setUnauthorizedHandler(handler?: () => void) {
  unauthorizedHandler = handler
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const headers = new Headers(init?.headers)
  headers.set('Content-Type', 'application/json')
  if (csrfToken && isWriteMethod(init?.method)) {
    headers.set('X-CSRF-Token', csrfToken)
  }
  const res = await fetch(path, {
    ...init,
    credentials: 'same-origin',
    headers,
  })
  if (res.status === 401) {
    setCSRFToken()
    unauthorizedHandler?.()
  }
  if (!res.ok) {
    const body = await res.text()
    throw new Error(body || `${res.status} ${res.statusText}`)
  }
  if (res.status === 204) {
    return undefined as T
  }
  return res.json() as Promise<T>
}

function isWriteMethod(method?: string) {
  const value = (method ?? 'GET').toUpperCase()
  return value === 'POST' || value === 'PUT' || value === 'PATCH' || value === 'DELETE'
}

function qs(params: QueryParams) {
  const search = new URLSearchParams()
  Object.entries(params).forEach(([key, value]) => {
    if (value !== undefined && value !== '') {
      search.set(key, String(value))
    }
  })
  const value = search.toString()
  return value ? `?${value}` : ''
}

export const api = {
  me: () => request<AuthUser>('/api/auth/me'),
  login: async (username: string, password: string) => {
    const user = await request<AuthUser>('/api/auth/login', {
      method: 'POST',
      body: JSON.stringify({ username, password }),
    })
    setCSRFToken(user.csrf_token)
    return user
  },
  logout: () => request<void>('/api/auth/logout', { method: 'POST' }),
  targets: (params: QueryParams = {}) => request<Target[]>(`/api/targets${qs(params)}`),
  createTarget: (target: Partial<Target>) =>
    request<Target>('/api/targets', { method: 'POST', body: JSON.stringify(target) }),
  updateTarget: (id: number, target: Partial<Target>) =>
    request<Target>(`/api/targets/${id}`, { method: 'PATCH', body: JSON.stringify(target) }),
  deleteTarget: (id: number) => request<void>(`/api/targets/${id}`, { method: 'DELETE' }),
  setTargetEnabled: (id: number, enabled: boolean) =>
    request<{ id: number; enabled: boolean }>(`/api/targets/${id}/enabled`, {
      method: 'PATCH',
      body: JSON.stringify({ enabled }),
    }),
  setJobEnabled: (job: string, enabled: boolean) =>
    request(`/api/jobs/${encodeURIComponent(job)}/enabled`, {
      method: 'PATCH',
      body: JSON.stringify({ enabled }),
    }),
  deleteJob: (job: string) => request(`/api/jobs/${encodeURIComponent(job)}`, { method: 'DELETE' }),
  runtimeTargets: (params: QueryParams = {}) => request<RuntimeTarget[]>(`/api/runtime/targets${qs(params)}`),
  runtimeJobs: () => request<RuntimeJobs>('/api/runtime/jobs'),
  metrics: () => request<MetricsSnapshot>('/api/metrics'),
  systemStatus: () => request<SystemStatus>('/api/system/status'),
  systemStart: () => request<SystemStatus>('/api/system/start', { method: 'POST' }),
  systemStop: () => request<SystemStatus>('/api/system/stop', { method: 'POST' }),
  dashboardOverview: (window = '15m') => request<DashboardOverview>(`/api/dashboard/overview${qs({ window })}`),
  dashboardServices: (params: QueryParams = {}) => request<ServiceDashboard>(`/api/dashboard/services${qs(params)}`),
  overview: (window = '15m') => request<OverviewStats>(`/api/stats/overview${qs({ window })}`),
  jobs: (window = '15m') => request<JobStats[]>(`/api/stats/jobs${qs({ window })}`),
  targetSeries: (id: number, window = '15m', step = '10s') =>
    request<TargetSeries>(`/api/stats/targets/${id}/series${qs({ window, step })}`),
  alerts: (params: QueryParams) => request<Alert[]>(`/api/alerts${qs(params)}`),
  alertEvents: (params: QueryParams) => request<AlertEvent[]>(`/api/alert-events${qs(params)}`),
}
