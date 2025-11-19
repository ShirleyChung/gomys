#!/usr/bin/env python
# -*- coding: utf-8 -*-

import os

# 建立 SCons 環境
env = Environment(ENV=os.environ)

# 專案設定
PROJECT_NAME = 'gomys'
OUTPUT_BIN = 'gomys'

# Go 編譯器設定
GO = 'go'
GOFLAGS = []

# 取得所有 Go 原始檔
go_sources = Glob('*.go') + Glob('comm/*.go') + Glob('connect/*.go') + Glob('items/*.go') + Glob('ui/*.go')

# 定義建置目標
def build_go_binary(target, source, env):
    """編譯 Go 專案"""
    cmd = f'{GO} build -o {target[0]} .'
    return os.system(cmd)

# 建立建置動作
build_action = Action(build_go_binary, 'Building Go binary: $TARGET')

# 定義主要建置目標
binary = env.Command(OUTPUT_BIN, go_sources, build_action)

# 預設目標
Default(binary)

# 清理目標
env.Clean(binary, [OUTPUT_BIN, '__pycache__'])

# 定義額外的目標
def run_target(target, source, env):
    """執行編譯好的程式"""
    return os.system(f'./{OUTPUT_BIN}')

def test_target(target, source, env):
    """執行測試"""
    return os.system(f'{GO} test ./...')

def tidy_target(target, source, env):
    """整理依賴"""
    return os.system(f'{GO} mod tidy')

def clean_target(target, source, env):
    """清理建置產物"""
    os.system(f'rm -f {OUTPUT_BIN}')
    return 0

# 註冊別名
env.Alias('run', binary, run_target)
env.Alias('test', [], test_target)
env.Alias('tidy', [], tidy_target)

# 顯示說明
Help("""
Type: 'scons' to build the binary
      'scons run' to build and run the program
      'scons test' to run tests
      'scons tidy' to tidy Go modules
      'scons -c' to clean build artifacts
""")
