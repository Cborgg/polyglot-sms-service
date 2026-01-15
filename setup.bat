@echo off
echo Fixing project structure...

REM Fix 1: Move SmsSenderApplication.java
echo Moving SmsSenderApplication.java...
move sms-sender\src\main\java\com\SmsSenderApplication.java sms-sender\src\main\java\com\sms\sender\

REM Fix 2: Delete wrong test file
echo Removing duplicate test file...
if exist sms-sender\src\test\SmsServiceTest.java del sms-sender\src\test\SmsServiceTest.java

REM Fix 3: Move test file to correct location
echo Moving test file to correct location...
if exist test\java\com\sms\sender\service\SmsServiceTest.java (
    move test\java\com\sms\sender\service\SmsServiceTest.java sms-sender\src\test\java\com\sms\sender\service\
)

REM Fix 4: Delete empty test folder at root
echo Removing root test folder...
if exist test rmdir /s /q test

REM Fix 5: Delete go.store
echo Removing go.store...
if exist sms-store\go.store del sms-store\go.store

echo.
echo ✓ Structure fixed! Run 'tree /F' to verify.
pause