import Taro from '@tarojs/taro'

import { apiUrl } from '../config/api'
import type { AgentStreamEvent, WorkspaceChange } from '../models/agent'
import { getAccessToken } from './auth_api'
import { ApiError, request } from './http'

function authHeaders(tenant: string): Record<string, string> {
  const token = getAccessToken()
  if (!token) {
    throw new ApiError('未登录', 401, 'unauthorized')
  }
  return {
    Authorization: `Bearer ${token}`,
    'X-Qtcloud-Tenant': tenant,
  }
}

function encode(value: string): string {
  return encodeURIComponent(value)
}

function extractErrorMessage(payload: unknown, status: number): ApiError {
  if (payload && typeof payload === 'object') {
    const record = payload as Record<string, any>
    const nested = record.error
    if (nested && typeof nested === 'object') {
      const code = typeof nested.code === 'string' ? nested.code : undefined
      const message = typeof nested.message === 'string' && nested.message.trim()
        ? nested.message.trim()
        : ''
      if (status === 502) {
        return new ApiError('助理服务暂时不可用', status, code)
      }
      if (status === 503) {
        return new ApiError('助理服务暂未启用', status, code)
      }
      return new ApiError(message || `请求失败（HTTP ${status}）`, status, code)
    }
    if (typeof nested === 'string' && nested.trim()) {
      return new ApiError(nested.trim(), status)
    }
  }
  if (status === 502) {
    return new ApiError('助理服务暂时不可用', status)
  }
  if (status === 503) {
    return new ApiError('助理服务暂未启用', status)
  }
  return new ApiError(`请求失败（HTTP ${status}）`, status)
}

export async function createOfficeAgent(tenant: string): Promise<string> {
  const body = await request<{ id?: unknown }>({
    url: apiUrl('/agents'),
    method: 'POST',
    header: authHeaders(tenant),
  })
  const id = body && typeof body.id === 'string' ? body.id : ''
  if (!id) {
    throw new ApiError('创建 Agent 失败：响应缺少 id')
  }
  return id
}

export async function deleteOfficeAgent(tenant: string, agentId: string): Promise<void> {
  await request<void>({
    url: apiUrl(`/agents/${encode(agentId)}`),
    method: 'DELETE',
    header: authHeaders(tenant),
  })
}

function parseEventBlock(block: string): AgentStreamEvent | null {
  let event = 'message'
  const dataLines: string[] = []
  for (const line of block.split(/\r?\n/)) {
    if (!line || line.startsWith(':')) {
      continue
    }
    if (line.startsWith('event:')) {
      event = line.slice(6).trim() || 'message'
    } else if (line.startsWith('data:')) {
      dataLines.push(line.slice(5).trimStart())
    }
  }
  if (dataLines.length === 0) {
    return null
  }
  const raw = dataLines.join('\n')
  let data: unknown = raw
  try {
    data = JSON.parse(raw)
  } catch {
    data = raw
  }
  return { event, data }
}

function createSSEParser(onEvent: (event: AgentStreamEvent) => void) {
  let buffer = ''
  return {
    feed(chunk: string) {
      buffer += chunk
      let index = buffer.indexOf('\n\n')
      while (index >= 0) {
        const block = buffer.slice(0, index)
        buffer = buffer.slice(index + 2)
        if (block.trim()) {
          const parsed = parseEventBlock(block)
          if (parsed) {
            onEvent(parsed)
          }
        }
        index = buffer.indexOf('\n\n')
      }
    },
    flush() {
      if (buffer.trim()) {
        const parsed = parseEventBlock(buffer)
        if (parsed) {
          onEvent(parsed)
        }
      }
      buffer = ''
    },
  }
}

function decodeUtf8(data: ArrayBuffer): string {
  try {
    if (typeof TextDecoder !== 'undefined') {
      return new TextDecoder('utf-8').decode(data)
    }
  } catch {
    // 继续走手工解码
  }
  const bytes = new Uint8Array(data)
  let encoded = ''
  for (let i = 0; i < bytes.length; i += 1) {
    encoded += `%${bytes[i].toString(16).padStart(2, '0')}`
  }
  try {
    return decodeURIComponent(encoded)
  } catch {
    return String.fromCharCode.apply(null, Array.from(bytes))
  }
}

function messageBody(message: string, project?: string) {
  if (project) {
    return { message, project }
  }
  return { message }
}

async function streamViaFetch(
  tenant: string,
  agentId: string,
  message: string,
  project: string | undefined,
  onEvent: (event: AgentStreamEvent) => void,
): Promise<void> {
  const response = await fetch(apiUrl(`/agents/${encode(agentId)}/messages`), {
    method: 'POST',
    headers: {
      ...authHeaders(tenant),
      'Content-Type': 'application/json',
      Accept: 'text/event-stream',
    },
    body: JSON.stringify(messageBody(message, project)),
  })
  if (!response.ok) {
    let payload: unknown = null
    try {
      payload = await response.json()
    } catch {
      payload = null
    }
    throw extractErrorMessage(payload, response.status)
  }
  if (!response.body) {
    throw new ApiError('助理服务未返回消息流')
  }
  const parser = createSSEParser(onEvent)
  const reader = response.body.getReader()
  const decoder = new TextDecoder('utf-8')
  while (true) {
    const { done, value } = await reader.read()
    if (done) {
      break
    }
    parser.feed(decoder.decode(value, { stream: true }))
  }
  parser.feed(decoder.decode())
  parser.flush()
}

function streamViaTaroRequest(
  tenant: string,
  agentId: string,
  message: string,
  project: string | undefined,
  onEvent: (event: AgentStreamEvent) => void,
): Promise<void> {
  return new Promise((resolve, reject) => {
    const parser = createSSEParser(onEvent)
    let settled = false
    const task = Taro.request({
      url: apiUrl(`/agents/${encode(agentId)}/messages`),
      method: 'POST',
      data: JSON.stringify(messageBody(message, project)),
      header: {
        ...authHeaders(tenant),
        'Content-Type': 'application/json',
        Accept: 'text/event-stream',
      },
      timeout: 120000,
      // 微信小程序开启分块接收以读取 SSE
      enableChunked: true,
      success: response => {
        if (settled) {
          return
        }
        settled = true
        if (response.statusCode >= 200 && response.statusCode < 300) {
          parser.feed(decodeUtf8(response.data as ArrayBuffer))
          parser.flush()
          resolve()
          return
        }
        let payload: unknown = response.data
        if (typeof payload === 'string') {
          try {
            payload = JSON.parse(payload)
          } catch {
            // 保留原始内容
          }
        }
        reject(extractErrorMessage(payload, response.statusCode))
      },
      fail: () => {
        if (settled) {
          return
        }
        settled = true
        reject(new ApiError('网络不可用，请检查网络后重试', 0, 'network_error'))
      },
    } as any)
    const chunkTask = task as unknown as {
      onChunkReceived?: (callback: (result: { data: ArrayBuffer }) => void) => void
    }
    if (chunkTask.onChunkReceived) {
      chunkTask.onChunkReceived(result => {
        parser.feed(decodeUtf8(result.data))
      })
    }
  })
}

export async function getWorkspaceChanges(
  tenant: string,
  agentId: string,
  project: string,
): Promise<WorkspaceChange[]> {
  const body = await request<{ changes?: unknown }>({
    url: apiUrl(`/agents/${encode(agentId)}/workspace/changes?project=${encode(project)}`),
    method: 'GET',
    header: authHeaders(tenant),
  })
  const items = Array.isArray(body.changes) ? body.changes : []
  return items
    .filter((item): item is Record<string, any> => Boolean(item) && typeof item === 'object')
    .map(item => ({
      action: typeof item.action === 'string' ? item.action : '',
      category: typeof item.category === 'string' ? item.category : '',
      resource: typeof item.resource === 'string' ? item.resource : '',
      path: typeof item.path === 'string' ? item.path : '',
      size: typeof item.size === 'number' ? item.size : undefined,
    }))
    .filter(item => item.path.length > 0)
}

export async function applyWorkspaceChanges(
  tenant: string,
  agentId: string,
  project: string,
): Promise<number> {
  const body = await request<{ applied?: unknown }>({
    url: apiUrl(`/agents/${encode(agentId)}/workspace/apply`),
    method: 'POST',
    data: JSON.stringify({ project }),
    header: {
      ...authHeaders(tenant),
      'Content-Type': 'application/json',
    },
  })
  return typeof body.applied === 'number' ? body.applied : 0
}

export async function streamOfficeMessage(
  tenant: string,
  agentId: string,
  message: string,
  project: string | undefined,
  onEvent: (event: AgentStreamEvent) => void,
): Promise<void> {
  if (process.env.TARO_ENV === 'h5') {
    await streamViaFetch(tenant, agentId, message, project, onEvent)
    return
  }
  await streamViaTaroRequest(tenant, agentId, message, project, onEvent)
}
