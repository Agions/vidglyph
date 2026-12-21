#!/usr/bin/env python3
"""
VidGlyph 桌面全套应用图标自动化生成脚本
- 从 public/logo.svg 渲染并生成 macOS ICNS、Windows ICO 及各尺寸 PNG 图标。
"""

import os
import shutil
import subprocess
from PIL import Image

def generate_icons():
    root_dir = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
    svg_path = os.path.join(root_dir, 'public', 'logo.svg')
    tmp_png = '/tmp/vidglyph_1024.png'
    build_dir = os.path.join(root_dir, 'build')
    darwin_dir = os.path.join(build_dir, 'darwin')
    windows_dir = os.path.join(build_dir, 'windows')
    os.makedirs(darwin_dir, exist_ok=True)
    os.makedirs(windows_dir, exist_ok=True)

    print('[VidGlyph] 正在从 SVG 栅格化 1024x1024 高保真 PNG...')
    subprocess.run(['rsvg-convert', '-w', '1024', '-h', '1024', svg_path, '-o', tmp_png], check=True)

    img_master = Image.open(tmp_png).convert('RGBA')

    # 1. Wails v3 主图标与 Web 图标
    print('[VidGlyph] 生成 Wails v3 appicon.png 与 Web PNG 图标...')
    img_master.save(os.path.join(build_dir, 'appicon.png'))
    img_master.resize((512, 512), Image.Resampling.LANCZOS).save(os.path.join(root_dir, 'public', 'icon.png'))
    docs_public = os.path.join(root_dir, 'docs', 'public')
    if os.path.isdir(docs_public):
        img_master.resize((512, 512), Image.Resampling.LANCZOS).save(os.path.join(docs_public, 'logo.png'))

    # 2. Windows 多尺寸 ICO
    print('[VidGlyph] 生成 Windows 多尺寸 build/windows/icon.ico...')
    ico_sizes = [(16, 16), (24, 24), (32, 32), (48, 48), (64, 64), (128, 128), (256, 256)]
    img_master.save(os.path.join(windows_dir, 'icon.ico'), sizes=ico_sizes)
    img_master.resize((32, 32), Image.Resampling.LANCZOS).save(os.path.join(root_dir, 'public', 'favicon.ico'), sizes=[(16, 16), (32, 32)])
    if os.path.isdir(docs_public):
        img_master.resize((32, 32), Image.Resampling.LANCZOS).save(os.path.join(docs_public, 'favicon.ico'), sizes=[(16, 16), (32, 32)])

    # 3. macOS iconutil 生成标准 .icns
    print('[VidGlyph] 生成 macOS 原生 build/darwin/icons.icns...')
    iconset_dir = '/tmp/VidGlyph.iconset'
    shutil.rmtree(iconset_dir, ignore_errors=True)
    os.makedirs(iconset_dir, exist_ok=True)
    icns_specs = [
        ('icon_16x16.png', 16),
        ('icon_16x16@2x.png', 32),
        ('icon_32x32.png', 32),
        ('icon_32x32@2x.png', 64),
        ('icon_128x128.png', 128),
        ('icon_128x128@2x.png', 256),
        ('icon_256x256.png', 256),
        ('icon_256x256@2x.png', 512),
        ('icon_512x512.png', 512),
        ('icon_512x512@2x.png', 1024),
    ]
    for name, sz in icns_specs:
        img_master.resize((sz, sz), Image.Resampling.LANCZOS).save(os.path.join(iconset_dir, name))

    subprocess.run(['iconutil', '-c', 'icns', iconset_dir, '-o', os.path.join(darwin_dir, 'icons.icns')], check=True)
    print('[VidGlyph] 全套 Wails v3 桌面图标生成成功！')

if __name__ == '__main__':
    generate_icons()
