export default defineAppConfig({
  pages: [
    'pages/office/index',
    'pages/projects/index',
    'pages/products/index',
    'pages/mine/index'
  ],
  window: {
    backgroundTextStyle: 'light',
    navigationBarBackgroundColor: '#ededed',
    navigationBarTitleText: '量潮云 Lite',
    navigationBarTextStyle: 'black',
    backgroundColor: '#ededed'
  },
  tabBar: {
    color: '#7a7e83',
    selectedColor: '#07c160',
    backgroundColor: '#ffffff',
    borderStyle: 'black',
    list: [
      {
        pagePath: 'pages/office/index',
        text: '办公',
        iconPath: 'assets/tabbar/office.png',
        selectedIconPath: 'assets/tabbar/office-active.png'
      },
      {
        pagePath: 'pages/projects/index',
        text: '项目',
        iconPath: 'assets/tabbar/projects.png',
        selectedIconPath: 'assets/tabbar/projects-active.png'
      },
      {
        pagePath: 'pages/products/index',
        text: '产品',
        iconPath: 'assets/tabbar/products.png',
        selectedIconPath: 'assets/tabbar/products-active.png'
      },
      {
        pagePath: 'pages/mine/index',
        text: '我的',
        iconPath: 'assets/tabbar/mine.png',
        selectedIconPath: 'assets/tabbar/mine-active.png'
      }
    ]
  }
})
