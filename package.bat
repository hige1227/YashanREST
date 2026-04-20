@echo off
chcp 65001 >nul 2>&1
title YashanRest - 打包提交文件

echo ============================================
echo   YashanRest 参赛提交打包工具
echo ============================================
echo.

set OUTPUT=参赛提交_YashanRest

if exist "%OUTPUT%" rmdir /s /q "%OUTPUT%"
mkdir "%OUTPUT%"

echo [1/4] 复制源代码...
git archive --format=zip --prefix=YashanRest/ HEAD -o "%OUTPUT%/YashanRest-source.zip"
if %errorlevel% neq 0 (
    echo   Git archive failed, using direct copy...
    xcopy /e /i /q /exclude:package_exclude.txt . "%OUTPUT%\YashanRest-source\YashanRest\" >nul
)

echo [2/4] 复制参赛模板...
copy "参赛提交模板_已填写.md" "%OUTPUT%\" >nul

echo [3/4] 复制会话记录...
if exist "docs\sessions" (
    xcopy /e /i /q "docs\sessions" "%OUTPUT%\会话记录\" >nul
    echo   Found session exports
) else (
    echo   [WARNING] No session exports found in docs\sessions
    echo   Please export Claude Code sessions manually
)

echo [4/4] 生成最终压缩包...
echo.
echo ============================================
echo   打包完成！
echo ============================================
echo.
echo   输出目录: %OUTPUT%\
echo.
echo   请将以下文件也放入 %OUTPUT%\ 目录：
echo   - 展示视频 (MP4/MOV) 或展示文档 (Word)
echo   - 填写完整的参赛模板（个人信息部分）
echo   - 会话记录导出文件
echo.
echo   打包发送前请确认：
echo   1. 参赛模板中个人信息已填写
echo   2. 源代码压缩包完整
echo   3. 视频/展示文档已放入
echo   4. 会话记录已导出
echo.
echo   邮件发送至: liyanhong@sics.ac.cn
echo   邮件主题: 【YashanDB+YashanRest+你的昵称】
echo.
pause
