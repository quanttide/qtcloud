export interface TenantOption {
  name: string
  title?: string
  description?: string
  role: string
}

export interface ProjectSummary {
  name: string
  title: string
  description: string
  categories: string[]
  resources: number
  updatedAt?: string
}

export interface ProjectCategory {
  name: string
  title: string
  resources: number
  updatedAt?: string
}

export interface ProjectResource {
  name: string
  size: number
  etag?: string
  updatedAt?: string
}

export interface ProjectResourcePage {
  resources: ProjectResource[]
  nextCursor?: string
}

export interface ProjectResourceDetail extends ProjectResource {
  contentType?: string
  content: string
}
