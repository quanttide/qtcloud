import { useCallback, useEffect, useState } from 'react'
import { View, Text, Button } from '@tarojs/components'

import FeatureCard from '../../components/FeatureCard'
import type { LiteProduct } from '../../models/product'
import { listLiteProducts } from '../../services/product_api'
import { openFeature } from '../../utils/open_feature'
import './index.scss'

export default function ProductsPage() {
  const [products, setProducts] = useState<LiteProduct[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  const loadProducts = useCallback(async () => {
    setLoading(true)
    setError('')
    try {
      const list = await listLiteProducts()
      setProducts(list)
    } catch (err) {
      setProducts([])
      setError(err instanceof Error ? err.message : '加载功能列表失败')
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    void loadProducts()
  }, [loadProducts])

  return (
    <View className='qt-page products-page'>
      <View className='qt-header'>
        <Text className='qt-title'>产品</Text>
        <Text className='qt-subtitle'>量潮云 Lite 各产品入口。</Text>
      </View>

      {loading ? (
        <View className='qt-card qt-state'>
          <Text className='qt-state-text'>正在加载产品入口…</Text>
        </View>
      ) : error ? (
        <View className='qt-card qt-state'>
          <Text className='qt-state-title'>加载产品入口失败</Text>
          <Text className='qt-state-text'>{error}</Text>
          <Button className='qt-primary-button retryButton' onClick={() => { void loadProducts() }}>
            重试
          </Button>
        </View>
      ) : products.length === 0 ? (
        <View className='qt-card qt-state'>
          <Text className='qt-state-title'>暂无可用的产品入口</Text>
          <Text className='qt-state-text'>Provider 尚未返回 Lite 端产品入口。</Text>
          <Button className='qt-primary-button retryButton' onClick={() => { void loadProducts() }}>
            重新加载
          </Button>
        </View>
      ) : (
        <View className='featureList'>
          {products.map(product => (
            <FeatureCard key={product.id} product={product} onOpen={openFeature} />
          ))}
        </View>
      )}
    </View>
  )
}
