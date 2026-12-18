export default defineAppConfig({
  pages: [
    'pages/office/index',
    'pages/apps/index',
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
        text: '助理',
        iconPath: 'assets/tabbar/office.png',
        selectedIconPath: 'assets/tabbar/office-active.png'
      },
      {
        pagePath: 'pages/apps/index',
        text: '应用',
        iconPath: 'assets/tabbar/apps.png',
        selectedIconPath: 'assets/tabbar/apps-active.png'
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
