import { useEffect, useRef, useState } from 'react'
import Taro, { useDidShow } from '@tarojs/taro'
import { View, Text, Button, Input } from '@tarojs/components'

import type { AgentStreamEvent, OfficeMessage, WorkspaceChange } from '../../models/agent'
import type { ProjectSummary, TenantOption } from '../../models/project'
import {
  applyWorkspaceChanges,
  createOfficeAgent,
  deleteOfficeAgent,
  getWorkspaceChanges,
  streamOfficeMessage,
} from '../../services/agent_api'
import { clearAccessToken, getAccessToken } from '../../services/auth_api'
import { ApiError, describeError } from '../../services/http'
import {
  getStoredOfficeProject,
  getStoredTenant,
  listProjects,
  listTenants,
  storeOfficeProject,
  storeTenant,
} from '../../services/project_api'
import { roleLabel } from '../../utils/format'
import { clearLoginReturn, getLoginReturn, setLoginReturn } from '../../utils/login_return'
import './index.scss'

type Status = 'loading' | 'guest' | 'error' | 'ready'

const AGENT_KEY_PREFIX = 'qtcloud-lite-office-agent:'
const MESSAGES_KEY_PREFIX = 'qtcloud-lite-office-messages:'

function readCachedAgent(tenant: string): string {
  try {
    const value = Taro.getStorageSync(`${AGENT_KEY_PREFIX}${tenant}`)
    return typeof value === 'string' ? value : ''
  } catch {
    return ''
  }
}

function cacheAgent(tenant: string, agentId: string) {
  try {
    if (agentId) {
      Taro.setStorageSync(`${AGENT_KEY_PREFIX}${tenant}`, agentId)
    } else {
      Taro.removeStorageSync(`${AGENT_KEY_PREFIX}${tenant}`)
    }
  } catch {
    // 本地存储不可用时忽略
  }
}

function readCachedMessages(tenant: string): OfficeMessage[] {
  try {
    const raw = Taro.getStorageSync(`${MESSAGES_KEY_PREFIX}${tenant}`)
    if (typeof raw !== 'string' || !raw) {
      return []
    }
    const parsed = JSON.parse(raw)
    if (!Array.isArray(parsed)) {
      return []
    }
    return parsed
      .filter((item): item is Record<string, any> => Boolean(item) && typeof item === 'object')
      .map(item => ({
        id: typeof item.id === 'string' ? item.id : `${Date.now()}-${Math.random()}`,
        role: item.role === 'user' ? 'user' : 'agent',
        text: typeof item.text === 'string' ? item.text : '',
        statusLine: typeof item.statusLine === 'string' ? item.statusLine : undefined,
        streaming: false,
        error: typeof item.error === 'string' ? item.error : undefined,
      }))
  } catch {
    return []
  }
}

function cacheMessages(tenant: string, messages: OfficeMessage[]) {
  try {
    const payload = messages.map(message => ({
      id: message.id,
      role: message.role,
      text: message.text,
      error: message.error,
    }))
    Taro.setStorageSync(`${MESSAGES_KEY_PREFIX}${tenant}`, JSON.stringify(payload))
  } catch {
    // 本地存储不可用时忽略
  }
}

function tokenText(data: unknown): string {
  if (typeof data === 'string') {
    return data
  }
  if (data && typeof data === 'object') {
    const record = data as Record<string, any>
    for (const key of ['text', 'delta', 'content']) {
      if (typeof record[key] === 'string') {
        return record[key]
      }
    }
  }
  return ''
}

function errorText(data: unknown, fallback: string): string {
  if (typeof data === 'string' && data.trim()) {
    return data.trim()
  }
  if (data && typeof data === 'object') {
    const record = data as Record<string, any>
    for (const key of ['message', 'error', 'text']) {
      if (typeof record[key] === 'string' && record[key].trim()) {
        return record[key].trim()
      }
    }
  }
  return fallback
}

function toolStatus(event: string, data: unknown): string {
  if (event === 'tool_output') {
    return '工具已返回结果'
  }
  if (event === 'tool_end') {
    return '工具执行完成'
  }
  let target = ''
  if (data && typeof data === 'object') {
    const record = data as Record<string, any>
    for (const key of ['path', 'file', 'name', 'tool', 'command']) {
      if (typeof record[key] === 'string' && record[key].trim()) {
        target = record[key].trim()
        break
      }
    }
  }
  return target ? `正在处理 ${target}` : '正在执行工具…'
}

function changeActionLabel(action: string): string {
  switch (action) {
    case 'create':
      return '新增'
    case 'update':
      return '更新'
    case 'delete':
      return '删除'
    default:
      return action || '变更'
  }
}

function appendAssistant(
  messages: OfficeMessage[],
  id: string,
  update: (message: OfficeMessage) => OfficeMessage,
): OfficeMessage[] {
  return messages.map(message => (message.id === id ? update(message) : message))
}

export default function OfficePage() {
  const [status, setStatus] = useState<Status>('loading')
  const [guestMessage, setGuestMessage] = useState('')
  const [error, setError] = useState('')

  const [tenants, setTenants] = useState<TenantOption[]>([])
  const [tenant, setTenant] = useState('')
  const [orgOpen, setOrgOpen] = useState(false)

  const [projects, setProjects] = useState<ProjectSummary[]>([])
  const [project, setProject] = useState('')
  const [projectOpen, setProjectOpen] = useState(false)

  const [agentId, setAgentId] = useState('')
  const [agentPreparing, setAgentPreparing] = useState(false)
  const [agentError, setAgentError] = useState('')
  const [sessionError, setSessionError] = useState('')

  const [messages, setMessages] = useState<OfficeMessage[]>([])
  const [input, setInput] = useState('')
  const [sending, setSending] = useState(false)
  const [sendError, setSendError] = useState('')

  const [changes, setChanges] = useState<WorkspaceChange[]>([])
  const [changesLoading, setChangesLoading] = useState(false)
  const [changesError, setChangesError] = useState('')
  const [applying, setApplying] = useState(false)
  const [applyMessage, setApplyMessage] = useState('')

  const initializedRef = useRef(false)
  const statusRef = useRef(status)
  statusRef.current = status
  const tenantRef = useRef(tenant)
  tenantRef.current = tenant
  const projectRef = useRef(project)
  projectRef.current = project
  const agentIdRef = useRef(agentId)
  agentIdRef.current = agentId
  const messagesRef = useRef(messages)
  messagesRef.current = messages
  const showHandlerRef = useRef<() => void>(() => {})
  const preparingRef = useRef(false)

  useEffect(() => {
    if (process.env.TARO_ENV === 'h5') {
      return
    }
    Taro.setNavigationBarTitle({ title: '办公' })
  }, [])

  const updateMessages = (updater: (prev: OfficeMessage[]) => OfficeMessage[]) => {
    setMessages(prev => {
      const next = updater(prev)
      messagesRef.current = next
      return next
    })
  }

  const resetToGuest = (message: string, rememberReturn = true) => {
    if (rememberReturn) {
      setLoginReturn({ returnToOffice: true, tenant: tenantRef.current || undefined })
    }
    clearAccessToken()
    setStatus('guest')
    setGuestMessage(message)
    setTenants([])
    setTenant('')
    setOrgOpen(false)
    setProjects([])
    projectRef.current = ''
    setProject('')
    setProjectOpen(false)
    setAgentId('')
    setMessages([])
    setInput('')
    setAgentError('')
    setSessionError('')
    setSendError('')
    setChanges([])
    setChangesLoading(false)
    setChangesError('')
    setApplying(false)
    setApplyMessage('')
  }

  const handleError = (err: unknown, fallback: string): string => {
    if (err instanceof ApiError && err.status === 401) {
      resetToGuest('登录已过期，请重新登录。')
      return ''
    }
    if (err instanceof ApiError && err.status === 503) {
      return '办公服务暂未启用'
    }
    if (err instanceof ApiError && err.status === 502) {
      return '办公服务暂时不可用'
    }
    return describeError(err, fallback)
  }

  const loadWorkspaceChanges = async (
    targetTenant: string,
    targetAgent: string,
    targetProject: string,
  ) => {
    if (!targetProject) {
      setChanges([])
      setChangesError('')
      return
    }
    setChangesLoading(true)
    setChangesError('')
    setApplyMessage('')
    try {
      const list = await getWorkspaceChanges(targetTenant, targetAgent, targetProject)
      if (
        tenantRef.current !== targetTenant ||
        agentIdRef.current !== targetAgent ||
        projectRef.current !== targetProject
      ) {
        return
      }
      setChanges(list)
    } catch (err) {
      const message = handleError(err, '读取项目资料变更失败')
      if (message) {
        setChangesError(message)
      }
    } finally {
      setChangesLoading(false)
    }
  }

  const applyProjectChanges = async () => {
    const currentTenant = tenantRef.current
    const currentAgent = agentIdRef.current
    const currentProject = projectRef.current
    if (applying || !currentTenant || !currentAgent || !currentProject) {
      return
    }
    setApplying(true)
    setChangesError('')
    try {
      await applyWorkspaceChanges(currentTenant, currentAgent, currentProject)
      setChanges([])
      setApplyMessage('已保存到项目资源。')
    } catch (err) {
      const message = handleError(err, '保存项目资料失败，请稍后重试')
      if (message) {
        setChangesError(message)
      }
    } finally {
      setApplying(false)
    }
  }

  const ensureAgent = async (targetTenant: string, forceNew = false): Promise<string> => {
    if (preparingRef.current) {
      return ''
    }
    if (!forceNew) {
      const cached = readCachedAgent(targetTenant)
      if (cached) {
        setAgentId(cached)
        agentIdRef.current = cached
        setAgentError('')
        return cached
      }
    } else {
      cacheAgent(targetTenant, '')
    }
    preparingRef.current = true
    setAgentPreparing(true)
    setAgentError('')
    try {
      const created = await createOfficeAgent(targetTenant)
      cacheAgent(targetTenant, created)
      setAgentId(created)
      agentIdRef.current = created
      return created
    } catch (err) {
      const message = handleError(err, '创建会话失败')
      if (message) {
        setAgentError(message)
      }
      return ''
    } finally {
      preparingRef.current = false
      setAgentPreparing(false)
    }
  }

  const loadMessagesFor = (targetTenant: string) => {
    const cached = readCachedMessages(targetTenant)
    messagesRef.current = cached
    setMessages(cached)
  }

  const loadProjectsFor = async (targetTenant: string, preferred?: string) => {
    if (tenantRef.current !== targetTenant) {
      return
    }
    setProjectOpen(false)
    const stored = preferred !== undefined ? preferred : getStoredOfficeProject(targetTenant)
    try {
      const list = await listProjects(targetTenant)
      if (tenantRef.current !== targetTenant) {
        return
      }
      setProjects(list)
      const next = stored && list.some(item => item.name === stored) ? stored : ''
      projectRef.current = next
      setProject(next)
      if (next !== stored) {
        storeOfficeProject(targetTenant, next)
      }
    } catch (err) {
      if (err instanceof ApiError && err.status === 401) {
        resetToGuest('登录已过期，请重新登录。')
        return
      }
      if (tenantRef.current !== targetTenant) {
        return
      }
      setProjects([])
      projectRef.current = ''
      setProject('')
    }
  }

  const selectProject = (name: string) => {
    projectRef.current = name
    setProject(name)
    setProjectOpen(false)
    storeOfficeProject(tenantRef.current, name)
    setSendError('')
    setChanges([])
    setChangesError('')
    setApplyMessage('')
  }

  const selectTenant = (name: string) => {
    if (name === tenantRef.current) {
      setOrgOpen(false)
      return
    }
    tenantRef.current = name
    setTenant(name)
    storeTenant(name)
    setOrgOpen(false)
    setProjects([])
    projectRef.current = ''
    setProject('')
    setProjectOpen(false)
    setAgentId('')
    agentIdRef.current = ''
    setAgentError('')
    setSessionError('')
    setSendError('')
    setInput('')
    setChanges([])
    setChangesLoading(false)
    setChangesError('')
    setApplying(false)
    setApplyMessage('')
    loadMessagesFor(name)
    void loadProjectsFor(name)
    void ensureAgent(name)
  }

  const load = async () => {
    if (!getAccessToken()) {
      setStatus('guest')
      setGuestMessage('')
      setTenants([])
      setTenant('')
      setMessages([])
      setAgentId('')
      return
    }
    setStatus('loading')
    setError('')
    try {
      const list = await listTenants()
      setTenants(list)
      if (list.length === 0) {
        setTenant('')
        setMessages([])
        setAgentId('')
        setStatus('ready')
        clearLoginReturn()
        return
      }
      const target = getLoginReturn()
      const stored = getStoredTenant()
      const selected =
        target && target.tenant && list.some(item => item.name === target.tenant)
          ? target.tenant
          : list.some(item => item.name === stored)
            ? stored
            : list[0].name
      tenantRef.current = selected
      setTenant(selected)
      storeTenant(selected)
      setProjects([])
      projectRef.current = ''
      setProject('')
      setProjectOpen(false)
      loadMessagesFor(selected)
      setStatus('ready')
      if (target) {
        clearLoginReturn()
      }
      void loadProjectsFor(selected)
      await ensureAgent(selected)
    } catch (err) {
      const message = handleError(err, '加载组织失败')
      if (message) {
        setError(message)
        setStatus('error')
      }
    }
  }

  showHandlerRef.current = () => {
    const token = getAccessToken()
    if (!initializedRef.current) {
      initializedRef.current = true
      void load()
      return
    }
    if (!token) {
      if (statusRef.current !== 'guest') {
        clearLoginReturn()
        setStatus('guest')
        setGuestMessage('')
        setTenants([])
        setTenant('')
        setMessages([])
        setAgentId('')
        setAgentError('')
        setSessionError('')
        setSendError('')
      }
      return
    }
    if (statusRef.current === 'guest' || statusRef.current === 'error') {
      void load()
      return
    }
    if (statusRef.current === 'ready') {
      const stored = getStoredTenant()
      const current = tenantRef.current
      if (stored && stored !== current && tenants.some(item => item.name === stored)) {
        selectTenant(stored)
        return
      }
      const storedProject = getStoredOfficeProject(current)
      if (storedProject !== projectRef.current) {
        void loadProjectsFor(current, storedProject)
      }
    }
  }

  useDidShow(() => {
    showHandlerRef.current()
  })

  const startNewConversation = async () => {
    if (sending || agentPreparing) {
      return
    }
    const currentTenant = tenantRef.current
    if (!currentTenant) {
      return
    }
    setSessionError('')
    setSendError('')
    if (agentIdRef.current) {
      try {
        await deleteOfficeAgent(currentTenant, agentIdRef.current)
      } catch {
        // 删除失败不阻断新会话创建
      }
    }
    cacheAgent(currentTenant, '')
    cacheMessages(currentTenant, [])
    setAgentId('')
    agentIdRef.current = ''
    messagesRef.current = []
    setMessages([])
    setInput('')
    setChanges([])
    setChangesError('')
    setApplyMessage('')
    await ensureAgent(currentTenant, true)
  }

  const send = async () => {
    const text = input.trim()
    const currentTenant = tenantRef.current
    if (!text || sending || agentPreparing || !currentTenant) {
      return
    }
    let activeAgent = agentIdRef.current
    if (!activeAgent) {
      activeAgent = await ensureAgent(currentTenant)
      if (!activeAgent) {
        return
      }
    }
    const now = Date.now()
    const userMessage: OfficeMessage = {
      id: `u-${now}`,
      role: 'user',
      text,
    }
    const assistantId = `a-${now}`
    const assistantMessage: OfficeMessage = {
      id: assistantId,
      role: 'agent',
      text: '',
      streaming: true,
    }
    setInput('')
    setSendError('')
    setApplyMessage('')
    setChangesError('')
    setChanges([])
    setSending(true)
    updateMessages(prev => [...prev, userMessage, assistantMessage])

    const currentTenantSnapshot = currentTenant
    const currentProject = projectRef.current
    const onEvent = (event: AgentStreamEvent) => {
      if (event.event === 'token') {
        const chunk = tokenText(event.data)
        if (chunk) {
          updateMessages(prev =>
            appendAssistant(prev, assistantId, message => ({
              ...message,
              text: message.text + chunk,
              statusLine: undefined,
            })),
          )
        }
        return
      }
      if (event.event === 'thinking') {
        updateMessages(prev =>
          appendAssistant(prev, assistantId, message => ({
            ...message,
            statusLine: '正在思考…',
          })),
        )
        return
      }
      if (
        event.event === 'tool_start' ||
        event.event === 'tool_output' ||
        event.event === 'tool_end'
      ) {
        updateMessages(prev =>
          appendAssistant(prev, assistantId, message => ({
            ...message,
            statusLine: toolStatus(event.event, event.data),
          })),
        )
        return
      }
      if (event.event === 'done') {
        updateMessages(prev =>
          appendAssistant(prev, assistantId, message => ({
            ...message,
            streaming: false,
            statusLine: undefined,
          })),
        )
        return
      }
      if (event.event === 'error') {
        const message = errorText(event.data, '消息处理失败')
        updateMessages(prev =>
          appendAssistant(prev, assistantId, item => ({
            ...item,
            streaming: false,
            statusLine: undefined,
            error: message,
          })),
        )
        setSendError(message)
      }
    }

    try {
      await streamOfficeMessage(currentTenantSnapshot, activeAgent, text, currentProject || undefined, onEvent)
      updateMessages(prev =>
        appendAssistant(prev, assistantId, message =>
          message.streaming ? { ...message, streaming: false, statusLine: undefined } : message,
        ),
      )
      if (currentProject) {
        void loadWorkspaceChanges(currentTenantSnapshot, activeAgent, currentProject)
      }
    } catch (err) {
      if (err instanceof ApiError && err.status === 401) {
        resetToGuest('登录已过期，请重新登录。')
        return
      }
      if (err instanceof ApiError && err.status === 404 && err.message.indexOf('项目') >= 0) {
        const message = '所选项目不存在或已被删除，请重新选择项目资料。'
        setSendError(message)
        projectRef.current = ''
        setProject('')
        storeOfficeProject(currentTenantSnapshot, '')
        void loadProjectsFor(currentTenantSnapshot)
        updateMessages(prev =>
          appendAssistant(prev, assistantId, item => ({
            ...item,
            streaming: false,
            statusLine: undefined,
            error: message,
          })),
        )
        return
      }
      if (err instanceof ApiError && err.status === 404) {
        cacheAgent(currentTenantSnapshot, '')
        setAgentId('')
        agentIdRef.current = ''
        setSessionError('会话已失效，请重新开始。')
        updateMessages(prev =>
          appendAssistant(prev, assistantId, message => ({
            ...message,
            streaming: false,
            statusLine: undefined,
            error: '会话已失效',
          })),
        )
        return
      }
      const message = handleError(err, '发送失败，请稍后重试')
      updateMessages(prev =>
        appendAssistant(prev, assistantId, item => ({
          ...item,
          streaming: false,
          statusLine: undefined,
          error: message,
        })),
      )
      setSendError(message)
    } finally {
      setSending(false)
      cacheMessages(currentTenantSnapshot, messagesRef.current)
    }
  }

  const goLogin = () => {
    setLoginReturn({ returnToOffice: true, tenant: tenant || undefined })
    void Taro.switchTab({ url: '/pages/mine/index' })
  }

  const toggleOrgPanel = () => {
    if (tenants.length <= 1) {
      return
    }
    setOrgOpen(open => !open)
  }

  const currentTenant = tenants.find(item => item.name === tenant)
  const currentTenantName = currentTenant
    ? currentTenant.title || currentTenant.name || tenant
    : tenant

  const renderOrgSelector = () => {
    if (tenants.length === 0) {
      return null
    }
    return (
      <View className='workspaceSection'>
        <Text className='workspaceLabel'>组织</Text>
        {tenants.length > 1 ? (
          <View className={orgOpen ? 'workspaceCard workspaceCardOpen' : 'workspaceCard'}>
            <View className='workspaceSelector' hoverClass='tap-hover' onClick={toggleOrgPanel}>
              <Text className='workspaceName'>{currentTenantName}</Text>
              <Text className='workspaceChevron'>{orgOpen ? '▲' : '▼'}</Text>
            </View>
            {orgOpen ? (
              <View className='workspaceOptions'>
                {tenants.map(item => {
                  const active = item.name === tenant
                  return (
                    <View
                      key={item.name}
                      className={active ? 'workspaceOption workspaceOptionActive' : 'workspaceOption'}
                      hoverClass='tap-hover'
                      onClick={() => { selectTenant(item.name) }}
                    >
                      <View className='workspaceOptionText'>
                        <Text className='workspaceOptionName'>{item.title || item.name}</Text>
                        {item.title ? (
                          <Text className='workspaceOptionSub'>{item.name}</Text>
                        ) : null}
                      </View>
                      <Text
                        className={
                          active ? 'workspaceOptionRole workspaceOptionRoleActive' : 'workspaceOptionRole'
                        }
                      >
                        {active ? '✓ ' : ''}{roleLabel(item.role || '')}
                      </Text>
                    </View>
                  )
                })}
              </View>
            ) : null}
          </View>
        ) : (
          <View className='workspaceSelector workspaceSelectorStatic'>
            <Text className='workspaceName'>{currentTenantName}</Text>
            <Text className='workspaceRole'>
              {roleLabel(currentTenant ? currentTenant.role || '' : '')}
            </Text>
          </View>
        )}
      </View>
    )
  }

  const renderProjectSelector = () => {
    if (!tenant) {
      return null
    }
    const currentProject = projects.find(item => item.name === project)
    const currentProjectName = currentProject ? currentProject.title || currentProject.name : '不附加项目资料'
    return (
      <View className='workspaceSection'>
        <Text className='workspaceLabel'>项目资料</Text>
        {projects.length > 0 ? (
          <View className={projectOpen ? 'workspaceCard workspaceCardOpen' : 'workspaceCard'}>
            <View
              className='workspaceSelector'
              hoverClass='tap-hover'
              onClick={() => setProjectOpen(open => !open)}
            >
              <Text className='workspaceName'>{currentProjectName}</Text>
              <Text className='workspaceChevron'>{projectOpen ? '▲' : '▼'}</Text>
            </View>
            {projectOpen ? (
              <View className='workspaceOptions'>
                <View
                  className={!project ? 'workspaceOption workspaceOptionActive' : 'workspaceOption'}
                  hoverClass='tap-hover'
                  onClick={() => selectProject('')}
                >
                  <View className='workspaceOptionText'>
                    <Text className='workspaceOptionName'>不附加项目资料</Text>
                  </View>
                  {!project ? (
                    <Text className='workspaceOptionRole workspaceOptionRoleActive'>✓</Text>
                  ) : null}
                </View>
                {projects.map(item => {
                  const active = item.name === project
                  return (
                    <View
                      key={item.name}
                      className={active ? 'workspaceOption workspaceOptionActive' : 'workspaceOption'}
                      hoverClass='tap-hover'
                      onClick={() => selectProject(item.name)}
                    >
                      <View className='workspaceOptionText'>
                        <Text className='workspaceOptionName'>{item.title || item.name}</Text>
                        {item.title ? (
                          <Text className='workspaceOptionSub'>{item.name}</Text>
                        ) : null}
                      </View>
                      {active ? (
                        <Text className='workspaceOptionRole workspaceOptionRoleActive'>✓</Text>
                      ) : null}
                    </View>
                  )
                })}
              </View>
            ) : null}
          </View>
        ) : (
          <View className='workspaceSelector workspaceSelectorStatic'>
            <Text className='workspaceName'>不附加项目资料</Text>
          </View>
        )}
      </View>
    )
  }

  const renderChat = () => {
    if (agentError) {
      return (
        <View className='qt-card qt-state'>
          <Text className='qt-state-title'>创建会话失败</Text>
          <Text className='qt-state-text'>{agentError}</Text>
          <Button
            className='qt-primary-button actionButton'
            onClick={() => { void ensureAgent(tenant, true) }}
          >
            重试
          </Button>
        </View>
      )
    }
    if (agentPreparing) {
      return (
        <View className='qt-card qt-state'>
          <Text className='qt-state-text'>正在准备对话…</Text>
        </View>
      )
    }
    return (
      <>
        {sessionError ? (
          <View className='qt-card qt-state'>
            <Text className='qt-state-title'>会话已失效</Text>
            <Text className='qt-state-text'>{sessionError}</Text>
            <Button className='qt-primary-button actionButton' onClick={() => { void startNewConversation() }}>
              重新开始
            </Button>
          </View>
        ) : null}

        {messages.length === 0 ? (
          <View className='qt-card qt-state'>
            <Text className='qt-state-title'>还没有消息</Text>
            <Text className='qt-state-text'>
              输入问题，开始和这个组织的 Agent 对话。选择项目资料后，Agent 可以读取该项目的资源。
            </Text>
          </View>
        ) : (
          <View className='messageList'>
            {messages.map(message => (
              <View
                key={message.id}
                className={message.role === 'user' ? 'messageRow messageRowUser' : 'messageRow'}
              >
                <View className={message.role === 'user' ? 'messageBubble messageBubbleUser' : 'messageBubble'}>
                  {message.role === 'agent' ? (
                    <Text className='messageAuthor'>Agent</Text>
                  ) : null}
                  {message.text ? <Text className='messageText'>{message.text}</Text> : null}
                  {message.statusLine ? (
                    <Text className='messageStatus'>· {message.statusLine}</Text>
                  ) : null}
                  {message.streaming && !message.text && !message.statusLine ? (
                    <Text className='messageStatus'>正在思考…</Text>
                  ) : null}
                  {message.error ? <Text className='messageError'>{message.error}</Text> : null}
                </View>
              </View>
            ))}
          </View>
        )}

        {changesLoading ? (
          <Text className='changesLoading'>正在检查项目资料变更…</Text>
        ) : null}

        {changes.length > 0 ? (
          <View className='qt-card changesCard'>
            <Text className='changesTitle'>Agent 修改了项目资料</Text>
            <Text className='changesHint'>确认后写回项目资源，未确认前不会改动项目。</Text>
            {changes.map(change => (
              <View className='changeRow' key={`${change.action}-${change.path}`}>
                <Text className='changeAction'>{changeActionLabel(change.action)}</Text>
                <Text className='changeName'>{change.category} / {change.resource}</Text>
              </View>
            ))}
            <View className='changesActions'>
              <Button
                className='qt-secondary-button changesButton'
                disabled={applying}
                onClick={() => { setChanges([]); setChangesError('') }}
              >
                稍后处理
              </Button>
              <Button
                className='qt-primary-button changesButton'
                disabled={applying}
                onClick={() => { void applyProjectChanges() }}
              >
                {applying ? '保存中…' : '保存到项目'}
              </Button>
            </View>
          </View>
        ) : null}

        {applyMessage ? <Text className='changesSuccess'>{applyMessage}</Text> : null}

        {changesError ? (
          <View className='qt-card sendErrorCard'>
            <Text className='errorText'>{changesError}</Text>
          </View>
        ) : null}

        {sendError && !sessionError ? (
          <View className='qt-card sendErrorCard'>
            <Text className='errorText'>{sendError}</Text>
          </View>
        ) : null}

        <View className='qt-card composer'>
          <Input
            className='composerInput'
            value={input}
            placeholder='输入消息'
            onInput={event => setInput(event.detail.value)}
          />
          <Button
            className='qt-primary-button composerButton'
            disabled={sending || agentPreparing || !input.trim() || !agentId}
            onClick={() => { void send() }}
          >
            {sending ? '发送中…' : '发送'}
          </Button>
        </View>
      </>
    )
  }

  return (
    <View className='qt-page office-page'>
      {status === 'guest' ? (
        <View>
          <View className='qt-header'>
            <Text className='qt-title'>办公</Text>
            <Text className='qt-subtitle'>与组织 Agent 对话。</Text>
          </View>
          <View className='qt-card qt-state'>
            <Text className='qt-state-title'>登录后与组织 Agent 对话</Text>
            <Text className='qt-state-text'>
              {guestMessage || '办公 Agent 按组织隔离，需要先登录量潮账号。'}
            </Text>
            <Button className='qt-primary-button actionButton' onClick={goLogin}>
              去登录
            </Button>
          </View>
        </View>
      ) : status === 'loading' ? (
        <View className='qt-card qt-state'>
          <Text className='qt-state-text'>正在加载办公页…</Text>
        </View>
      ) : status === 'error' ? (
        <View className='qt-card qt-state'>
          <Text className='qt-state-title'>加载办公页失败</Text>
          <Text className='qt-state-text'>{error}</Text>
          <Button className='qt-primary-button actionButton' onClick={() => { void load() }}>
            重试
          </Button>
        </View>
      ) : (
        <>
          <View className='officeHeader'>
            <View className='qt-header officeTitleBlock'>
              <Text className='qt-title'>办公</Text>
              <Text className='qt-subtitle'>与组织 Agent 对话。</Text>
            </View>
            {tenant ? (
              <Text
                className='newChatAction'
                onClick={() => { void startNewConversation() }}
              >
                新对话
              </Text>
            ) : null}
          </View>

          {tenants.length === 0 ? (
            <View className='qt-card qt-state'>
              <Text className='qt-state-title'>当前账号还没有可访问的组织</Text>
              <Text className='qt-state-text'>登录并加入组织后即可开始办公。</Text>
            </View>
          ) : (
            <>
              {renderOrgSelector()}
              {renderProjectSelector()}
              {tenant ? renderChat() : null}
            </>
          )}
        </>
      )}
    </View>
  )
}
