import { useCallback, useState } from 'react'
import Taro, { useDidShow } from '@tarojs/taro'
import { View, Text, Button, ScrollView } from '@tarojs/components'

import type { ProjectSummary, TenantOption } from '../../models/project'
import { clearAccessToken, getAccessToken } from '../../services/auth_api'
import {
  getStoredTenant,
  listProjects,
  listTenants,
  storeTenant,
} from '../../services/project_api'
import { ApiError } from '../../services/http'
import { formatDateTime } from '../../utils/format'
import './index.scss'

type Status = 'loading' | 'guest' | 'error' | 'ready'

export default function ProjectsPage() {
  const [status, setStatus] = useState<Status>('loading')
  const [tenants, setTenants] = useState<TenantOption[]>([])
  const [tenant, setTenant] = useState('')
  const [projects, setProjects] = useState<ProjectSummary[]>([])
  const [error, setError] = useState('')

  const loadProjects = useCallback(async (selectedTenant: string) => {
    setStatus('loading')
    setError('')
    try {
      const list = await listProjects(selectedTenant)
      setProjects(list)
      setStatus('ready')
    } catch (err) {
      if (err instanceof ApiError && err.status === 401) {
        clearAccessToken()
        setStatus('guest')
        return
      }
      setError(err instanceof Error ? err.message : '加载项目失败')
      setStatus('error')
    }
  }, [])

  const load = useCallback(async () => {
    if (!getAccessToken()) {
      setStatus('guest')
      setProjects([])
      setTenants([])
      setTenant('')
      return
    }
    setStatus('loading')
    setError('')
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
      await loadProjects(selected)
    } catch (err) {
      if (err instanceof ApiError && err.status === 401) {
        clearAccessToken()
        setStatus('guest')
        return
      }
      setError(err instanceof Error ? err.message : '加载组织失败')
      setStatus('error')
    }
  }, [loadProjects])

  useDidShow(() => {
    void load()
  })

  const selectTenant = (name: string) => {
    if (name === tenant) {
      return
    }
    setTenant(name)
    storeTenant(name)
    void loadProjects(name)
  }

  const openProject = (project: ProjectSummary) => {
    if (!tenant) {
      return
    }
    Taro.navigateTo({
      url: `/pages/project/index?tenant=${encodeURIComponent(tenant)}&project=${encodeURIComponent(project.name)}`,
    })
  }

  return (
    <View className='qt-page projects-page'>
      <View className='qt-header'>
        <Text className='qt-title'>项目</Text>
        <Text className='qt-subtitle'>查看项目、类别与资源。</Text>
      </View>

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
      ) : (
        <>
          {tenants.length > 1 ? (
            <View className='tenantBar'>
              <Text className='tenantLabel'>当前组织</Text>
              <ScrollView scrollX className='tenantList'>
                {tenants.map(item => (
                  <View
                    key={item.name}
                    className={item.name === tenant ? 'tenantChip tenantChipActive' : 'tenantChip'}
                    onClick={() => selectTenant(item.name)}
                  >
                    <Text className='tenantChipText'>{item.title || item.name}</Text>
                  </View>
                ))}
              </ScrollView>
            </View>
          ) : tenants.length === 1 ? (
            <View className='tenantBar'>
              <Text className='tenantLabel'>当前组织</Text>
              <Text className='tenantName'>{tenants[0].title || tenants[0].name}</Text>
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
                <View key={project.name} className='projectItem' onClick={() => openProject(project)}>
                  <View className='projectHead'>
                    <Text className='projectTitle'>{project.title}</Text>
                    <Text className='projectArrow'>›</Text>
                  </View>
                  <Text className='projectName'>{project.name}</Text>
                  {project.description ? (
                    <Text className='projectDesc'>{project.description}</Text>
                  ) : null}
                  <View className='projectMeta'>
                    <Text className='metaText'>{project.categories.length} 个类别</Text>
                    <Text className='metaText'>{project.resources} 个资源</Text>
                    {project.updatedAt ? (
                      <Text className='metaText'>{formatDateTime(project.updatedAt)}</Text>
                    ) : null}
                  </View>
                </View>
              ))}
            </View>
          )}
        </>
      )}
    </View>
  )
}
