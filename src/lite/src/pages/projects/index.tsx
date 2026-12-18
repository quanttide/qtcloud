import { useEffect, useRef, useState } from 'react'
import Taro, { useDidShow, usePageScroll, usePullDownRefresh } from '@tarojs/taro'
import { View, Text, Button, ScrollView } from '@tarojs/components'

import MarkdownView from '../../components/MarkdownView'
import type {
  ProjectCategory,
  ProjectResource,
  ProjectResourceDetail,
  ProjectSummary,
  TenantOption,
} from '../../models/project'
import { clearAccessToken, getAccessToken } from '../../services/auth_api'
import { ApiError, describeError } from '../../services/http'
import {
  getResource,
  getStoredTenant,
  listCategories,
  listProjects,
  listResources,
  listTenants,
  storeOfficeProject,
  storeTenant,
} from '../../services/project_api'
import { formatShortDate, formatSize, roleLabel } from '../../utils/format'
import {
  clearLoginReturn,
  getLoginReturn,
  setLoginReturn,
} from '../../utils/login_return'
import './index.scss'

type Status = 'loading' | 'guest' | 'error' | 'ready'
type ViewMode = 'list' | 'project' | 'resource'

export default function ProjectsPage() {
  const [status, setStatus] = useState<Status>('loading')
  const [guestMessage, setGuestMessage] = useState('')
  const [error, setError] = useState('')

  const [tenants, setTenants] = useState<TenantOption[]>([])
  const [tenant, setTenant] = useState('')
  const [workspaceOpen, setWorkspaceOpen] = useState(false)
  const [projects, setProjects] = useState<ProjectSummary[]>([])

  const [view, setView] = useState<ViewMode>('list')
  const [projectDetail, setProjectDetail] = useState<ProjectSummary | null>(null)
  const [detailLoading, setDetailLoading] = useState(false)
  const [detailError, setDetailError] = useState('')
  const [categories, setCategories] = useState<ProjectCategory[]>([])
  const [selectedCategory, setSelectedCategory] = useState('')
  const [resources, setResources] = useState<ProjectResource[]>([])
  const [nextCursor, setNextCursor] = useState('')
  const [loadingResources, setLoadingResources] = useState(false)
  const [loadingMore, setLoadingMore] = useState(false)
  const [resourceError, setResourceError] = useState('')

  const [resourceName, setResourceName] = useState('')
  const [resourceDetail, setResourceDetail] = useState<ProjectResourceDetail | null>(null)
  const [resourceLoading, setResourceLoading] = useState(false)
  const [resourceLoadError, setResourceLoadError] = useState('')
  const [showSource, setShowSource] = useState(false)

  const scrollRef = useRef(0)
  const listScrollRef = useRef(0)
  const projectScrollRef = useRef(0)
  const statusRef = useRef(status)
  statusRef.current = status
  const viewRef = useRef(view)
  viewRef.current = view
  const showHandlerRef = useRef<() => void>(() => {})
  const initializedRef = useRef(false)

  usePageScroll(result => {
    scrollRef.current = result.scrollTop
  })

  useEffect(() => {
    if (process.env.TARO_ENV === 'h5') {
      return
    }
    if (view === 'list') {
      Taro.setNavigationBarTitle({ title: '项目' })
    } else if (view === 'project' && projectDetail) {
      Taro.setNavigationBarTitle({ title: projectDetail.title || projectDetail.name })
    } else if (view === 'resource' && resourceName) {
      Taro.setNavigationBarTitle({ title: resourceName })
    }
  }, [projectDetail, resourceName, view])

  const scrollTo = (top: number) => {
    setTimeout(() => {
      void Taro.pageScrollTo({ scrollTop: top, duration: 0 })
    }, 50)
  }

  const resetToGuest = (message: string, rememberReturn = true) => {
    if (rememberReturn) {
      setLoginReturn({
        returnToProjects: true,
        view: view === 'list' ? undefined : view === 'resource' ? 'resource' : 'project',
        tenant: tenant || undefined,
        project: projectDetail ? projectDetail.name : undefined,
        category: selectedCategory || undefined,
        resource: view === 'resource' && resourceName ? resourceName : undefined,
      })
    }
    clearAccessToken()
    setStatus('guest')
    setGuestMessage(message)
    setView('list')
    setTenants([])
    setTenant('')
    setProjects([])
    setProjectDetail(null)
    setResourceDetail(null)
    setResourceName('')
    setDetailError('')
    setResourceLoadError('')
  }

  const handleError = (err: unknown, fallback: string): string => {
    if (err instanceof ApiError && err.status === 401) {
      resetToGuest('登录已过期，请重新登录。')
      return ''
    }
    return describeError(err, fallback)
  }

  const loadResourcesFor = async (
    currentTenant: string,
    currentProject: string,
    categoryName: string,
    cursor?: string,
    append = false,
  ) => {
    if (!categoryName) {
      setResources([])
      setNextCursor('')
      return
    }
    if (append) {
      setLoadingMore(true)
    } else {
      setLoadingResources(true)
      setResources([])
      setNextCursor('')
    }
    setResourceError('')
    try {
      const page = await listResources(currentTenant, currentProject, categoryName, cursor)
      setResources(prev => (append ? [...prev, ...page.resources] : page.resources))
      setNextCursor(page.nextCursor || '')
    } catch (err) {
      const message = handleError(err, '加载资源失败')
      if (message) {
        setResourceError(message)
      }
    } finally {
      setLoadingResources(false)
      setLoadingMore(false)
    }
  }

  const loadResource = async (
    name: string,
    context?: { tenant?: string; project?: string; category?: string },
  ) => {
    const activeTenant = context && context.tenant ? context.tenant : tenant
    const activeProject =
      context && context.project ? context.project : projectDetail ? projectDetail.name : undefined
    const activeCategory = context && context.category ? context.category : selectedCategory
    if (!activeProject || !activeCategory) {
      return
    }
    setResourceLoading(true)
    setResourceLoadError('')
    setResourceDetail(null)
    try {
      const detail = await getResource(activeTenant, activeProject, activeCategory, name)
      setResourceDetail(detail)
    } catch (err) {
      const message = handleError(err, '加载资源失败')
      if (message) {
        setResourceLoadError(message)
      }
    } finally {
      setResourceLoading(false)
    }
  }

  const openProject = async (
    project: ProjectSummary,
    options?: {
      tenant?: string
      category?: string
      resource?: string
      keepScroll?: boolean
    },
  ) => {
    const activeTenant = options && options.tenant ? options.tenant : tenant
    if (!options || !options.keepScroll) {
      listScrollRef.current = scrollRef.current
    }
    setView('project')
    setProjectDetail(project)
    setCategories([])
    setSelectedCategory('')
    setResources([])
    setNextCursor('')
    setDetailError('')
    setResourceError('')
    setDetailLoading(true)
    scrollTo(0)
    try {
      const [detail, categoryList] = await Promise.all([
        getProject(activeTenant, project.name),
        listCategories(activeTenant, project.name),
      ])
      if (!detail) {
        setDetailError('项目不存在或已被移除')
        return
      }
      setProjectDetail(detail)
      setCategories(categoryList)
      const requested = categoryList.find(
        category => options && category.name === options.category,
      )
      const chosen = requested ? requested.name : categoryList.length > 0 ? categoryList[0].name : ''
      setSelectedCategory(chosen)
      if (chosen) {
        await loadResourcesFor(activeTenant, project.name, chosen)
      }
      if (options && options.resource && chosen) {
        setResourceName(options.resource)
        setShowSource(false)
        setView('resource')
        await loadResource(options.resource, {
          tenant: activeTenant,
          project: project.name,
          category: chosen,
        })
      }
    } catch (err) {
      const message = handleError(err, '加载项目失败')
      if (message) {
        setDetailError(message)
      }
    } finally {
      setDetailLoading(false)
    }
  }

  const refreshList = async (): Promise<void> => {
    if (!tenant) {
      return
    }
    try {
      const list = await listProjects(tenant)
      setProjects(list)
      setStatus('ready')
    } catch (err) {
      if (err instanceof ApiError && err.status === 401) {
        resetToGuest('登录已过期，请重新登录。')
        return
      }
      Taro.showToast({ title: describeError(err, '刷新项目失败'), icon: 'none' })
    }
  }

  const load = async () => {
    if (!getAccessToken()) {
      setStatus('guest')
      setGuestMessage('')
      setView('list')
      setTenants([])
      setProjects([])
      setTenant('')
      return
    }
    setStatus('loading')
    setError('')
    setView('list')
    try {
      const list = await listTenants()
      setTenants(list)
      if (list.length === 0) {
        setTenant('')
        setProjects([])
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
      setTenant(selected)
      storeTenant(selected)
      const projectList = await listProjects(selected)
      setProjects(projectList)
      setStatus('ready')
      if (target) {
        clearLoginReturn()
        if (target.view && target.project) {
          const project = projectList.find(item => item.name === target.project)
          if (project) {
            await openProject(project, {
              tenant: selected,
              category: target.category,
              resource: target.view === 'resource' ? target.resource : undefined,
            })
          }
        }
      }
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
        setView('list')
        setTenants([])
        setProjects([])
        setTenant('')
        setProjectDetail(null)
        setResourceDetail(null)
        setResourceName('')
      }
      return
    }
    if (statusRef.current === 'ready') {
      if (viewRef.current === 'list') {
        void refreshList()
      }
      return
    }
    if (statusRef.current === 'guest' || statusRef.current === 'error') {
      void load()
    }
  }

  useDidShow(() => {
    showHandlerRef.current()
  })

  usePullDownRefresh(() => {
    const finish = () => {
      void Taro.stopPullDownRefresh()
    }
    if (statusRef.current !== 'ready') {
      finish()
      return
    }
    if (view === 'list') {
      void refreshList().finally(finish)
      return
    }
    if (view === 'project' && projectDetail) {
      void openProject(projectDetail, { keepScroll: true, category: selectedCategory }).finally(finish)
      return
    }
    if (view === 'resource' && resourceName) {
      void loadResource(resourceName).finally(finish)
      return
    }
    finish()
  })

  const selectCategory = (name: string) => {
    if (!projectDetail || name === selectedCategory) {
      return
    }
    setSelectedCategory(name)
    setResourceError('')
    void loadResourcesFor(tenant, projectDetail.name, name)
  }

  const loadMore = () => {
    if (!nextCursor || !selectedCategory || !projectDetail || loadingMore) {
      return
    }
    void loadResourcesFor(tenant, projectDetail.name, selectedCategory, nextCursor, true)
  }

  const openResource = (resource: ProjectResource) => {
    if (!projectDetail || !selectedCategory) {
      return
    }
    projectScrollRef.current = scrollRef.current
    setResourceName(resource.name)
    setShowSource(false)
    setView('resource')
    scrollTo(0)
    void loadResource(resource.name)
  }

  const backToList = () => {
    setView('list')
    setWorkspaceOpen(false)
    setProjectDetail(null)
    setResourceDetail(null)
    setResourceName('')
    restoreScroll(listScrollRef.current)
  }

  const backToProject = () => {
    setView('project')
    setResourceDetail(null)
    setResourceLoadError('')
    restoreScroll(projectScrollRef.current)
  }

  const restoreScroll = (top: number) => {
    setTimeout(() => {
      void Taro.pageScrollTo({ scrollTop: top, duration: 0 })
    }, 50)
  }

  const selectTenant = (name: string) => {
    if (name === tenant) {
      return
    }
    setTenant(name)
    storeTenant(name)
    setWorkspaceOpen(false)
    setProjectDetail(null)
    setResourceDetail(null)
    setResourceName('')
    setView('list')
    listScrollRef.current = 0
    scrollTo(0)
    setStatus('loading')
    setError('')
    void listProjects(name)
      .then(list => {
        setProjects(list)
        setStatus('ready')
      })
      .catch(err => {
        const message = handleError(err, '加载项目失败')
        if (message) {
          setError(message)
          setStatus('error')
        }
      })
  }

  const toggleWorkspacePanel = () => {
    if (tenants.length <= 1) {
      return
    }
    setWorkspaceOpen(open => !open)
  }

  const pickWorkspace = (name: string) => {
    if (name === tenant) {
      setWorkspaceOpen(false)
      return
    }
    selectTenant(name)
  }

  const goLogin = () => {
    setLoginReturn({ returnToProjects: true })
    void Taro.switchTab({ url: '/pages/mine/index' })
  }

  const goOffice = (projectName?: string) => {
    if (tenant) {
      storeTenant(tenant)
      if (projectName) {
        storeOfficeProject(tenant, projectName)
      }
    }
    void Taro.switchTab({ url: '/pages/office/index' })
  }

  const currentTenant = tenants.find(item => item.name === tenant)
  const currentTenantName = currentTenant
    ? currentTenant.title || currentTenant.name || tenant
    : tenant

  const renderList = () => (
    <>
      <View className='qt-header'>
        <Text className='qt-title'>项目</Text>
        <Text className='qt-subtitle'>浏览组织中的项目与资源。</Text>
      </View>

      {tenants.length > 0 ? (
        <View className='workspaceSection'>
          <Text className='workspaceLabel'>组织</Text>
          {tenants.length > 1 ? (
            <View className={workspaceOpen ? 'workspaceCard workspaceCardOpen' : 'workspaceCard'}>
              <View
                className='workspaceSelector'
                hoverClass='tap-hover'
                onClick={toggleWorkspacePanel}
              >
                <Text className='workspaceName'>{currentTenantName}</Text>
                <Text className='workspaceChevron'>{workspaceOpen ? '▲' : '▼'}</Text>
              </View>
              {workspaceOpen ? (
                <View className='workspaceOptions'>
                  {tenants.map(item => {
                    const active = item.name === tenant
                    return (
                      <View
                        key={item.name}
                        className={active ? 'workspaceOption workspaceOptionActive' : 'workspaceOption'}
                        hoverClass='tap-hover'
                        onClick={() => { pickWorkspace(item.name) }}
                      >
                        <View className='workspaceOptionText'>
                          <Text className='workspaceOptionName'>{item.title || item.name}</Text>
                          {item.title ? (
                            <Text className='workspaceOptionSub'>{item.name}</Text>
                          ) : null}
                        </View>
                        <Text className={active ? 'workspaceOptionRole workspaceOptionRoleActive' : 'workspaceOptionRole'}>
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
      ) : null}

      {projects.length === 0 ? (
        <View className='qt-card qt-state'>
          <Text className='qt-state-title'>还没有项目</Text>
          <Text className='qt-state-text'>
            {tenants.length === 0 ? '当前账号还没有可访问的组织。' : '当前组织里还没有项目。'}
          </Text>
        </View>
      ) : (
        <View className='projectList'>
          {projects.map(project => (
            <View
              key={project.name}
              className='projectItem'
              hoverClass='tap-hover'
              onClick={() => { void openProject(project) }}
            >
              <View className='projectHead'>
                <Text className='projectTitle'>{project.title}</Text>
                <Text className='projectArrow'>›</Text>
              </View>
              <Text className='projectName'>{project.name}</Text>
              {project.description ? (
                <Text className='projectDesc'>{project.description}</Text>
              ) : null}
              <View className='projectMeta'>
                <Text className='metaText'>
                  {project.categories.length} 个类别 · {project.resources} 个资源
                </Text>
                {project.updatedAt ? (
                  <Text className='metaMuted'>更新于 {formatShortDate(project.updatedAt)}</Text>
                ) : null}
              </View>
            </View>
          ))}
        </View>
      )}
    </>
  )

  const renderProject = () => (
    <>
      <View className='backBar' hoverClass='tap-hover' onClick={backToList}>
        <Text className='backText'>‹ 返回项目列表</Text>
      </View>
      {detailLoading ? (
        <View className='qt-card qt-state'>
          <Text className='qt-state-text'>正在加载项目…</Text>
        </View>
      ) : detailError ? (
        <View className='qt-card qt-state'>
          <Text className='qt-state-title'>加载项目失败</Text>
          <Text className='qt-state-text'>{detailError}</Text>
          <Button
            className='qt-primary-button actionButton'
            onClick={() => {
              if (projectDetail) {
                void openProject(projectDetail, { keepScroll: true })
              }
            }}
          >
            重试
          </Button>
        </View>
      ) : projectDetail ? (
        <>
          <View className='qt-card'>
            <Text className='projectTitle'>{projectDetail.title}</Text>
            <Text className='projectName'>{projectDetail.name}</Text>
            {projectDetail.description ? (
              <Text className='projectDesc'>{projectDetail.description}</Text>
            ) : null}
            <View className='projectMeta'>
              <Text className='metaText'>
                {categories.length} 个类别 · {projectDetail.resources} 个资源
              </Text>
              {projectDetail.updatedAt ? (
                <Text className='metaMuted'>更新于 {formatShortDate(projectDetail.updatedAt)}</Text>
              ) : null}
            </View>
            <View className='projectActions'>
              <Button
                className='qt-secondary-button smallButton'
                onClick={() => { goOffice(projectDetail.name) }}
              >
                与 Agent 对话
              </Button>
            </View>
          </View>

          <View className='qt-card'>
            <Text className='qt-section-title'>类别</Text>
            {categories.length === 0 ? (
              <Text className='emptyText'>该项目还没有启用类别。</Text>
            ) : (
              <ScrollView scrollX className='categoryList'>
                {categories.map(category => (
                  <View
                    key={category.name}
                    className={
                      category.name === selectedCategory
                        ? 'categoryChip categoryChipActive'
                        : 'categoryChip'
                    }
                    hoverClass='tap-hover'
                    onClick={() => selectCategory(category.name)}
                  >
                    <Text className='categoryTitle'>{category.title}</Text>
                    <Text className='categoryCount'>{category.resources}</Text>
                  </View>
                ))}
              </ScrollView>
            )}
          </View>

          <View className='qt-card'>
            <Text className='qt-section-title'>资源</Text>
            {resourceError ? (
              <View className='resourceError'>
                <Text className='errorText'>{resourceError}</Text>
                <Button
                  className='qt-secondary-button smallButton'
                  onClick={() => {
                    if (projectDetail) {
                      void loadResourcesFor(tenant, projectDetail.name, selectedCategory)
                    }
                  }}
                >
                  重试
                </Button>
              </View>
            ) : loadingResources ? (
              <Text className='emptyText'>正在加载资源…</Text>
            ) : resources.length === 0 ? (
              <Text className='emptyText'>
                {categories.length === 0 ? '启用类别后，资源会显示在这里。' : '该类别下还没有资源。'}
              </Text>
            ) : (
              <View className='resourceList'>
                {resources.map(resource => (
                  <View
                    key={resource.name}
                    className='resourceItem'
                    hoverClass='tap-hover'
                    onClick={() => openResource(resource)}
                  >
                    <View className='resourceHead'>
                      <Text className='resourceName'>{resource.name}</Text>
                      <Text className='resourceArrow'>›</Text>
                    </View>
                    <Text className='resourceMetaText'>
                      {formatSize(resource.size)}
                      {resource.updatedAt ? ` · ${formatShortDate(resource.updatedAt)}更新` : ''}
                    </Text>
                  </View>
                ))}
                {nextCursor ? (
                  <Button
                    className='qt-secondary-button loadMoreButton'
                    disabled={loadingMore}
                    onClick={loadMore}
                  >
                    {loadingMore ? '加载中…' : '加载更多'}
                  </Button>
                ) : null}
              </View>
            )}
          </View>
        </>
      ) : null}
    </>
  )

  const renderResource = () => (
    <>
      <View className='backBar' hoverClass='tap-hover' onClick={backToProject}>
        <Text className='backText'>‹ 返回项目详情</Text>
      </View>
      {resourceLoading ? (
        <View className='qt-card qt-state'>
          <Text className='qt-state-text'>正在加载资源…</Text>
        </View>
      ) : resourceLoadError ? (
        <View className='qt-card qt-state'>
          <Text className='qt-state-title'>加载资源失败</Text>
          <Text className='qt-state-text'>{resourceLoadError}</Text>
          <Button
            className='qt-primary-button actionButton'
            onClick={() => { void loadResource(resourceName) }}
          >
            重试
          </Button>
        </View>
      ) : resourceDetail ? (
        <>
          <View className='qt-card'>
            <Text className='resourceTitle'>{resourceDetail.name}</Text>
            <View className='resourceMeta'>
              <Text className='metaText'>
                {selectedCategory} · {formatSize(resourceDetail.size)}
              </Text>
              {resourceDetail.updatedAt ? (
                <Text className='metaText'>更新于 {formatShortDate(resourceDetail.updatedAt)}</Text>
              ) : null}
            </View>
            <View className='sourceRow'>
              <Text className='sourceToggle' onClick={() => setShowSource(value => !value)}>
                {showSource ? '查看渲染' : '查看源码'}
              </Text>
            </View>
          </View>
          <View className='qt-card contentCard'>
            {showSource ? (
              <Text className='resourceSource'>{resourceDetail.content || '（空资源）'}</Text>
            ) : (
              <MarkdownView content={resourceDetail.content || ''} />
            )}
          </View>
        </>
      ) : null}
    </>
  )

  return (
    <View className='qt-page projects-page'>
      {status === 'guest' ? (
        <View>
          <View className='qt-header'>
            <Text className='qt-title'>项目</Text>
            <Text className='qt-subtitle'>浏览组织中的项目与资源。</Text>
          </View>
          <View className='qt-card qt-state'>
            <Text className='qt-state-title'>登录后查看项目</Text>
            <Text className='qt-state-text'>
              {guestMessage || '项目按组织隔离，需要先登录量潮账号。'}
            </Text>
            <Button className='qt-primary-button actionButton' onClick={goLogin}>
              去登录
            </Button>
          </View>
        </View>
      ) : status === 'loading' ? (
        <View className='qt-card qt-state'>
          <Text className='qt-state-text'>正在加载项目…</Text>
        </View>
      ) : status === 'error' ? (
        <View className='qt-card qt-state'>
          <Text className='qt-state-title'>加载项目失败</Text>
          <Text className='qt-state-text'>{error}</Text>
          <Button className='qt-primary-button actionButton' onClick={() => { void load() }}>
            重试
          </Button>
        </View>
      ) : view === 'project' ? (
        renderProject()
      ) : view === 'resource' ? (
        renderResource()
      ) : (
        renderList()
      )}
    </View>
  )
}
