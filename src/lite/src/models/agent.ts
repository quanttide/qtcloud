export interface AgentStreamEvent {
  event: string
  data: unknown
}

export interface OfficeMessage {
  id: string
  role: 'user' | 'agent'
  text: string
  statusLine?: string
  streaming?: boolean
  error?: string
}
