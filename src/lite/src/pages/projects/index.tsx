import { useCallback, useEffect, useState } from 'react'
import Taro, { useDidShow } from '@tarojs/taro'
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
  getProject,
  getResource,
  getStoredTenant,
  listCategories,
  listProjects,
  listResources,
  listTenants,
  storeTenant,
} from '../../services/project_api'
import { formatShortDate, formatSize, roleLabel } from '../../utils/format'
import './index.scss'

type Status = 'loading' | 'guest' | 'error' | 'ready'
type ViewMode = 'list' | 'project' | 'resource'

export default function ProjectsPage() {
  const [status, setStatus] = useState<Status>('loading')
  const [guestMessage, setGuestMessage] = useState('')
  const [error, setError] = useState('')

  const [tenants, setTenants] = useState<TenantOption[]>([])
  const [tenant, setTenant] = useState('')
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

  const resetToGuest = (message: string) => {
    clearAccessToken()
    setStatus('guest')
    setGuestMessage(message)
    setView('list')
    setTenants([])
    setProjects([])
    setProjectDetail(null)
    setResourceDetail(null)
  }

  const handleError = (err: unknown, fallback: string): string => {
    if (err instanceof ApiError && err.status === 401) {
      resetToGuest('登录已过期，请重新登录。')
      return ''
    }
    return describeError(err, fallback)
  }

  const loadProjectsFor = useCallback(async (selectedTenant: string) => {
    setStatus('loading')
    setError('')
    try {
      const list = await listProjects(selectedTenant)
      setProjects(list)
      setStatus('ready')
    } catch (err) {
      const message = handleError(err, '加载项目失败')
      if (!message) {
        return
      }
      setError(message)
      setStatus('error')
    }
  }, [])

  const load = useCallback(async () => {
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
        return
      }
      const stored = getStoredTenant()
      const selected = list.some(item => item.name === stored) ? stored : list[0].name
      setTenant(selected)
      storeTenant(selected)
      const projectList = await listProjects(selected)
      setProjects(projectList)
      setStatus('ready')
    } catch (err) {
      const message = handleError(err, '加载工作空间失败')
      if (!message) {
        return
      }
      setError(message)
      setStatus('error')
    }
  }, [])

  useDidShow(() => {
    void load()
  })

  useEffect(() => {
    if (view === 'list') {
      Taro.setNavigationBarTitle({ title: '项目' })
    } else if (view === 'project' && projectDetail) {
      Taro.setNavigationBarTitle({ title: projectDetail.title || projectDetail.name })
    } else if (view === 'resource' && resourceName) {
      Taro.setNavigationBarTitle({ title: resourceName })
    }
  }, [projectDetail, resourceName, view])

  const loadResourcesFor = useCallback(
    async (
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
        setNextCursor(page.nextCursor ?? '')
      } catch (err) {
        const message = handleError(err, '加载资源失败')
        if (!message) {
          return
        }
        setResourceError(message)
      } finally {
        setLoadingResources(false)
        setLoadingMore(false)
      }
    },
    [],
  )

  const openProject = useCallback(
    async (project: ProjectSummary) => {
      setView('project')
      setProjectDetail(project)
      setCategories([])
      setSelectedCategory('')
      setResources([])
      setNextCursor('')
      setDetailError('')
      setDetailLoading(true)
      try {
        const [detail, categoryList] = await Promise.all([
          getProject(tenant, project.name),
          listCategories(tenant, project.name),
        ])
        if (!detail) {
          setDetailError('项目不存在或已被移除')
          return
        }
        setProjectDetail(detail)
        setCategories(categoryList)
        const first = categoryList[0]?.name ?? ''
        setSelectedCategory(first)
        if (first) {
          await loadResourcesFor(tenant, project.name, first)
        }
      } catch (err) {
        const message = handleError(err, '加载项目失败')
        if (message) {
          setDetailError(message)
        }
      } finally {
        setDetailLoading(false)
      }
    },
    [loadResourcesFor, tenant],
  )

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

  const loadResource = useCallback(
    async (name: string) => {
      if (!projectDetail || !selectedCategory) {
        return
      }
      setResourceLoading(true)
      setResourceLoadError('')
      setResourceDetail(null)
      try {
        const detail = await getResource(tenant, projectDetail.name, selectedCategory, name)
        setResourceDetail(detail)
      } catch (err) {
        const message = handleError(err, '加载资源失败')
        if (message) {
          setResourceLoadError(message)
        }
      } finally {
        setResourceLoading(false)
      }
    },
    [projectDetail, selectedCategory, tenant],
  )

  const openResource = (resource: ProjectResource) => {
    setResourceName(resource.name)
    setShowSource(false)
    setView('resource')
    void loadResource(resource.name)
  }

  const backToList = () => {
    setView('list')
    setProjectDetail(null)
    setResourceDetail(null)
    setResourceName('')
  }

  const backToProject = () => {
    setView('project')
    setResourceDetail(null)
    setResourceLoadError('')
  }

  const selectTenant = (name: string) => {
    if (name === tenant) {
      return
    }
    setTenant(name)
    storeTenant(name)
    setProjectDetail(null)
    setResourceDetail(null)
    setView('list')
    void loadProjectsFor(name)
  }

  const openWorkspacePicker = () => {
    if (tenants.length === 0) {
      return
    }
    if (tenants.length === 1) {
      Taro.showToast({ title: '当前只有一个工作空间', icon: 'none' })
      return
    }
    Taro.showActionSheet({
      itemList: tenants.map(item => item.title || item.name),
      success: result => {
        const picked = tenants[result.tapIndex]
        if (picked) {
          selectTenant(picked.name)
        }
      },
    })
  }

  const currentTenant = tenants.find(item => item.name === tenant)

  const renderList = () => (
    <>
      <View className='qt-header'>
        <Text className='qt-title'>项目</Text>
        <Text className='qt-subtitle'>浏览组织中的项目与资源。</Text>
      </View>

      {tenants.length > 0 ? (
        <View
          className='workspaceCard'
          hoverClass='tap-hover'
          onClick={openWorkspacePicker}
        >
          <View className='workspaceInfo'>
            <Text className='workspaceLabel'>当前工作空间</Text>
            <Text className='workspaceName'>
              {currentTenant?.title || currentTenant?.name || tenant}
            </Text>
          </View>
          {tenants.length > 1 ? (
            <Text className='workspaceSwitch'>切换 ›</Text>
          ) : (
            <Text className='workspaceRole'>{roleLabel(currentTenant?.role || '')}</Text>
          )}
        </View>
      ) : null}

      {projects.length === 0 ? (
        <View className='qt-card qt-state'>
          <Text className='qt-state-title'>还没有项目</Text>
          <Text className='qt-state-text'>
            {tenants.length === 0 ? '当前账号还没有可访问的工作空间。' : '当前工作空间里还没有项目。'}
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
        <Text className='backText'>‹ 返回项目</Text>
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
                void openProject(projectDetail)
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
        <Text className='backText'>‹ 返回项目</Text>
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
            <View className='resourceTitleRow'>
              <Text className='resourceTitle'>{resourceDetail.name}</Text>
              <Text
                className='sourceToggle'
                onClick={() => setShowSource(value => !value)}
              >
                {showSource ? '查看渲染' : '查看源码'}
              </Text>
            </View>
            <View className='resourceMeta'>
              <Text className='metaText'>{selectedCategory}</Text>
              <Text className='metaText'>{formatSize(resourceDetail.size)}</Text>
              {resourceDetail.updatedAt ? (
                <Text className='metaText'>{formatShortDate(resourceDetail.updatedAt)}更新</Text>
              ) : null}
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
              {guestMessage || '项目按工作空间隔离，需要先登录量潮账号。'}
            </Text>
            <Button
              className='qt-primary-button actionButton'
              onClick={() => {
                void Taro.switchTab({ url: '/pages/mine/index' })
              }}
            >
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
