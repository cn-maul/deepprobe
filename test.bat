@echo off
REM Test script for DeepProbe (dxprobe)
REM Tests all major functionality

echo ========================================
echo DeepProbe (洞玄) Test Suite
echo ========================================
echo.

echo [Test 1] Version command
echo ------------------------
.\dxprobe.exe version
echo.

echo [Test 2] Help command
echo ---------------------
.\dxprobe.exe --help
echo.

echo [Test 3] Collect all modules (JSON)
echo ------------------------------------
.\dxprobe.exe collect --format json | Select-Object -First 20
echo.

echo [Test 4] Collect specific modules
echo ---------------------------------
.\dxprobe.exe collect --modules cpu,memory --format json
echo.

echo [Test 5] Inspect single module
echo ------------------------------
.\dxprobe.exe inspect network
echo.

echo [Test 6] Text format output
echo ---------------------------
.\dxprobe.exe collect --format text | Select-Object -First 30
echo.

echo [Test 7] Output to file
echo -----------------------
.\dxprobe.exe collect --output test_result.json
if exist test_result.json (
    echo ✓ File created successfully
    del test_result.json
    echo ✓ Test file cleaned up
) else (
    echo ✗ File creation failed
)
echo.

echo [Test 8] Schema command
echo -----------------------
.\dxprobe.exe schema | Select-Object -First 15
echo.

echo ========================================
echo All tests completed!
echo ========================================
