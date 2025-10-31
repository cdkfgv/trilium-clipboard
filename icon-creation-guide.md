# 如何创建 Trilium Clipboard Syncer 的 ICO 图标

## 方法一：使用在线转换工具（推荐）

1. 访问在线 SVG 到 ICO 转换网站：
   - https://convertio.co/svg-ico/
   - https://online-converter.com/svg_to_ico

2. 上传 [trilium-clipboard-icon.svg](file://d:/Develop/go/trilium-clipboard/trilium-clipboard-icon.svg) 文件

3. 选择输出格式为 ICO

4. 下载生成的 ICO 文件并重命名为 `trilium-clipboard-icon.ico`

## 方法二：使用 GIMP（免费图像编辑软件）

1. 下载并安装 GIMP (https://www.gimp.org/)

2. 打开 [trilium-clipboard-icon.svg](file://d:/Develop/go/trilium-clipboard/trilium-clipboard-icon.svg)

3. 调整画布大小为 256x256 像素

4. 导出为 ICO 格式：
   - 文件 → 导出为
   - 选择文件类型为 "Microsoft Windows Icon"
   - 保存为 `trilium-clipboard-icon.ico`

## 方法三：使用 ImageMagick 命令行工具

如果您已安装 ImageMagick：

```bash
magick convert trilium-clipboard-icon.svg -define icon:auto-resize=16,32,48,64,128,256 trilium-clipboard-icon.ico
```

## 使用图标

将生成的 `trilium-clipboard-icon.ico` 文件放置在项目根目录下，然后运行构建脚本：
- [build.bat](file://d:/Develop/go/trilium-clipboard/build.bat) 或 [build-ultimate.bat](file://d:/Develop/go/trilium-clipboard/build-ultimate.bat)

构建脚本会自动检测图标文件并将其嵌入到最终的可执行文件中。