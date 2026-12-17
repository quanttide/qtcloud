import { View, Text } from '@tarojs/components'

import { isLive, statusLabel, type LiteProduct } from '../models/product'
import ProductMark from './ProductMark'

interface FeatureCardProps {
  product: LiteProduct
  onOpen: (product: LiteProduct) => void
}

export default function FeatureCard({ product, onOpen }: FeatureCardProps) {
  const live = isLive(product)
  const actionText = process.env.TARO_ENV === 'h5' ? '打开' : '复制链接'
  return (
    <View
      className={live ? 'featureItem' : 'featureItem featureItemPlanned'}
      hoverClass='tap-hover'
      onClick={() => onOpen(product)}
    >
      <ProductMark id={product.id} name={product.name} />
      <View className='featureBody'>
        <View className='featureHead'>
          <Text className='featureName'>{product.name}</Text>
          <Text className={live ? 'featureStatus statusLive' : 'featureStatus statusPlanned'}>
            {statusLabel(product.status)}
          </Text>
        </View>
        <Text className='featureDesc'>{product.description || '暂无说明'}</Text>
        <Text className={live ? 'featureAction' : 'featureAction featureActionMuted'}>
          {live ? `${actionText} ›` : '暂未开放'}
        </Text>
      </View>
    </View>
  )
}
