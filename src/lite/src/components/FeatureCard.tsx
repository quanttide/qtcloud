import { View, Text } from '@tarojs/components'

import { isLive, statusLabel, type LiteProduct } from '../models/product'

interface FeatureCardProps {
  product: LiteProduct
  onOpen: (product: LiteProduct) => void
}

export default function FeatureCard({ product, onOpen }: FeatureCardProps) {
  const live = isLive(product)
  return (
    <View
      className={live ? 'featureItem' : 'featureItem featureItemPlanned'}
      onClick={() => onOpen(product)}
    >
      <View className='featureHead'>
        <Text className='featureName'>{product.name}</Text>
        <Text className={live ? 'featureStatus statusLive' : 'featureStatus statusPlanned'}>
          {statusLabel(product.status)}
        </Text>
      </View>
      <Text className='featureDesc'>{product.description || '暂无说明'}</Text>
      <Text className='featureUrl'>{product.url || '暂未开放'}</Text>
    </View>
  )
}
