import { useCallback, useEffect, useState } from 'react'
import Taro, { useRouter } from '@tarojs/taro'
import { View, Text, Button, ScrollView } from '@tarojs/components'

import type {
  ProjectCategory,
  ProjectResource,
  ProjectSummary,
} from '../../models/project'
import { clearAccessToken, getAccessToken } from '../../services/auth_api'
import { ApiError } from '../../services/http'
import {
  getProject,
  getStoredTenant,
  listCategories,
  listResources,
} from '../../services/project_api'
import { formatDateTime, formatSize } from '../../utils/format'
import './index.scss'

type Status = 'loading' | 'guest' | 'error' | 'ready'

export default function ProjectPage() {
  const router = useRouter()
  const tenant = router.params.tenant || getStoredTenant()
  const projectName = router.params.project || ''

  const [status, setStatus] = useState<Status>('loading')
  const [project, setProject] = useState<ProjectSummary | null>(null)
  const [categories, setCategories] = useState<ProjectCategory[]>([])
  const [selectedCategory, setSelectedCategory] = useState('')
  const [resources, setResources] = useState<ProjectResource[]>([])
  const [nextCursor, setNextCursor] = useState('')
  const [loadingResources, setLoadingResources] = useState(false)
  const [loadingMore, setLoadingMore] = useState(false)
  const [error, setError] = useState('')

  const loadResources = useCallback(
    async (categoryName: string, cursor?: string, append = false) => {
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
      setError('')
      try {
        const page = await listResources(tenant, projectName, categoryName, cursor)
        setResources(prev => (append ? [...prev, ...page.resources] : page.resources))
        setNextCursor(page.nextCursor ?? '')
      } catch (err) {
        if (err instanceof ApiError && err.status === 401) {
          clearAccessToken()
          setStatus('guest')
          return
        }
        setError(err instanceof Error ? err.message : '加载资源失败')
      } finally {
        setLoadingResources(false)
        setLoadingMore(false)
      }
    },
    [projectName, tenant],
  )

  const load = useCallback(async () => {
    if (!getAccessToken()) {
      setStatus('guest')
      return
    }
    if (!tenant || !projectName) {
      setError('缺少项目参数')
      setStatus('error')
      return
    }
    setStatus('loading')
    setError('')
    try {
      const [projectDetail, categoryList] = await Promise.all([
        getProject(tenant, projectName),
        listCategories(tenant, projectName),
      ])
      if (!projectDetail) {
        setError('项目不存在')
        setStatus('error')
        return
      }
      setProject(projectDetail)
      setCategories(categoryList)
      Taro.setNavigationBarTitle({ title: projectDetail.title || projectDetail.name })
      const first = categoryList[0]?.name ?? ''
      setSelectedCategory(first)
      setStatus('ready')
      if (first) {
        await loadResources(first)
      } else {
        setResources([])
        setNextCursor('')
      }
    } catch (err) {
      if (err instanceof ApiError && err.status === 401) {
        clearAccessToken()
        setStatus('guest')
        return
      }
      setError(err instanceof Error ? err.message : '加载项目失败')
      setStatus('error')
    }
  }, [loadResources, projectName, tenant])

  useEffect(() => {
    void load()
  }, [load])

  const selectCategory = (name: string) => {
    if (name === selectedCategory) {
      return
    }
    setSelectedCategory(name)
    setError('')
    void loadResources(name)
  }

  const loadMore = () => {
    if (!nextCursor || !selectedCategory || loadingMore) {
      return
    }
    void loadResources(selectedCategory, nextCursor, true)
  }

  const openResource = (resource: ProjectResource) => {
    if (!selectedCategory) {
      return
    }
    Taro.navigateTo({
      url:
        `/pages/resource/index?tenant=${encodeURIComponent(tenant)}` +
        `&project=${encodeURIComponent(projectName)}` +
        `&category=${encodeURIComponent(selectedCategory)}` +
        `&name=${encodeURIComponent(resource.name)}`,
    })
  }

  return (
    <View className='qt-page project-page'>
      {status === 'guest' ? (
        <View className='qt-card qt-state'>
          <Text className='qt-state-title'>登录后查看项目</Text>
          <Text className='qt-state-text'>项目按组织隔离，需要先登录量潮账号。</Text>
          <Button
            className='qt-primary-button actionButton'
            onClick={() => {
              void Taro.switchTab({ url: '/pages/mine/index' })
            }}
          >
            去登录
          </Button>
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
      ) : project ? (
        <>
          <View className='qt-card projectCard'>
            <Text className='projectTitle'>{project.title}</Text>
            <Text className='projectName'>{project.name}</Text>
            {project.description ? (
              <Text className='projectDesc'>{project.description}</Text>
            ) : null}
            <View className='projectMeta'>
              <Text className='metaText'>{categories.length} 个类别</Text>
              <Text className='metaText'>{project.resources} 个资源</Text>
              {project.updatedAt ? (
                <Text className='metaText'>{formatDateTime(project.updatedAt)}</Text>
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
            {error ? (
              <View className='resourceError'>
                <Text className='errorText'>{error}</Text>
                <Button
                  className='qt-secondary-button smallButton'
                  onClick={() => { void loadResources(selectedCategory) }}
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
                    onClick={() => openResource(resource)}
                  >
                    <View className='resourceHead'>
                      <Text className='resourceName'>{resource.name}</Text>
                      <Text className='resourceArrow'>›</Text>
                    </View>
                    <View className='resourceMeta'>
                      <Text className='metaText'>{formatSize(resource.size)}</Text>
                      {resource.updatedAt ? (
                        <Text className='metaText'>{formatDateTime(resource.updatedAt)}</Text>
                      ) : null}
                    </View>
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
    </View>
  )
}
