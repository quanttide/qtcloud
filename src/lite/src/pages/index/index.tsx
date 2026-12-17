import { useCallback, useEffect, useState } from 'react'
import { View, Text, Button } from '@tarojs/components'

import FeatureCard from '../../components/FeatureCard'
import type { LiteProduct } from '../../models/product'
import { listLiteProducts } from '../../services/product_api'
import { openFeature } from '../../utils/open_feature'
import './index.scss'

export default function Index() {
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
    <View className='index'>
      <View className='head'>
        <Text className='title'>量潮云 Lite</Text>
        <Text className='subtitle'>功能列表</Text>
      </View>

      {loading ? (
        <View className='state'>
          <Text className='stateText'>正在加载功能列表…</Text>
        </View>
      ) : error ? (
        <View className='state'>
          <Text className='stateTitle'>加载功能列表失败</Text>
          <Text className='stateText'>{error}</Text>
          <Button className='retryButton' onClick={() => { void loadProducts() }}>
            重试
          </Button>
        </View>
      ) : products.length === 0 ? (
        <View className='state'>
          <Text className='stateTitle'>暂无可用的功能入口</Text>
          <Text className='stateText'>Provider 尚未返回 Lite 端产品入口。</Text>
          <Button className='retryButton' onClick={() => { void loadProducts() }}>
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
