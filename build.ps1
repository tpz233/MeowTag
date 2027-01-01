param(
    [string]$ToolchainRoot = "",
    [string]$GoExe = "go",
    [switch]$RebuildTagLib,
    [switch]$Test,
    [string]$Output = ""
)
$ErrorActionPreference = "Stop"
if (!$ToolchainRoot) {
    foreach ($candidate in @("D:\rtools45\x86_64-w64-mingw32.static.posix", "C:\rtools45\x86_64-w64-mingw32.static.posix")) {
        if (Test-Path -LiteralPath (Join-Path $candidate "bin\g++.exe")) {
            $ToolchainRoot = $candidate
            break
        }
    }
}
if (!$ToolchainRoot) { throw "请用 -ToolchainRoot 指定 Windows amd64 GCC 工具链根目录，已验证 Rtools45 GCC 14.3.0。" }
$ToolchainRoot = (Resolve-Path -LiteralPath $ToolchainRoot).Path
$env:Path = (Join-Path $ToolchainRoot "bin") + ";" + $env:Path
$env:CGO_ENABLED = "1"
$env:CC = Join-Path $ToolchainRoot "bin\gcc.exe"
$env:CXX = Join-Path $ToolchainRoot "bin\g++.exe"
if (!(Test-Path -LiteralPath $env:CXX)) { throw "未找到 g++.exe" }
function Invoke-CheckedCommand {
    param([string]$File, [string[]]$Arguments)
    & $File @Arguments
    if ($LASTEXITCODE -ne 0) { throw "$File 执行失败，退出码 $LASTEXITCODE" }
}
Push-Location $PSScriptRoot
try {
    if ($RebuildTagLib) {
        $cmake = (Get-Command cmake.exe -ErrorAction Stop).Source
        $ninja = (Get-Command ninja.exe -ErrorAction Stop).Source
        $tar = Join-Path $env:SystemRoot "System32\tar.exe"
        if (!(Test-Path -LiteralPath $tar)) { $tar = (Get-Command tar.exe -ErrorAction Stop).Source }
        $deps = Join-Path $PSScriptRoot ".build\deps"
        New-Item -ItemType Directory -Force -Path $deps | Out-Null
        Invoke-CheckedCommand $tar @("-xf", "third_party_sources\taglib-2.1.1.tar.gz", "-C", $deps)
        Invoke-CheckedCommand $tar @("-xf", "third_party_sources\utfcpp-4.0.8.tar.gz", "-C", $deps)
        $zlib = Join-Path $ToolchainRoot "lib\libz.a"
        if (!(Test-Path -LiteralPath $zlib)) { throw "工具链需要静态 zlib 1.3.1 和头文件" }
        $build = Join-Path $PSScriptRoot ".build\taglib"
        Invoke-CheckedCommand $cmake @(
            "-S", "$deps\taglib-2.1.1", "-B", $build, "-G", "Ninja",
            "-DCMAKE_MAKE_PROGRAM=$ninja",
            "-DCMAKE_C_COMPILER=$env:CC", "-DCMAKE_CXX_COMPILER=$env:CXX",
            "-DCMAKE_BUILD_TYPE=Release", "-DBUILD_SHARED_LIBS=OFF",
            "-DBUILD_TESTING=OFF", "-DBUILD_BINDINGS=OFF", "-DBUILD_EXAMPLES=OFF",
            "-Dutf8cpp_INCLUDE_DIR=$deps\utfcpp-4.0.8\source",
            "-DZLIB_LIBRARY_RELEASE=$zlib", "-DZLIB_INCLUDE_DIR=$ToolchainRoot\include",
            "-DCMAKE_INSTALL_PREFIX=$PSScriptRoot\native"
        )
        Invoke-CheckedCommand $cmake @("--build", $build, "--parallel", "4")
        Invoke-CheckedCommand $cmake @("--install", $build)
        Copy-Item -LiteralPath $zlib -Destination "native\lib\libz.a" -Force
    }
    foreach ($library in @("native\lib\libtag.a", "native\lib\libz.a")) {
        if (!(Test-Path -LiteralPath $library)) { throw "缺少 $library，请使用 -RebuildTagLib" }
    }
    if ($Test) {
        Invoke-CheckedCommand $GoExe @("vet", "-mod=vendor", "-buildvcs=false", "./...")
        Invoke-CheckedCommand $GoExe @("test", "-mod=vendor", "-buildvcs=false", "-count=1", "./...")
    }
    if (!$Output) { $Output = Join-Path $PSScriptRoot "dist\MeowTag-1.6.1.exe" }
    $Output = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($Output)
    New-Item -ItemType Directory -Force -Path (Split-Path -Parent $Output) | Out-Null
    Invoke-CheckedCommand $GoExe @("build", "-mod=vendor", "-trimpath", "-buildvcs=false", "-ldflags", "-H windowsgui -s -w -extldflags=-static", "-o", $Output, ".")
    Write-Output "已生成 $Output"
} finally { Pop-Location }

