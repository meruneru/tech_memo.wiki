# 概要
## authenticationとauthorizationの違い
前者はサイトにログインするユーザーが、アカウントを作成した本人かをチェックする手続きを指す。
後者は上記に加えて、そのユーザーが特定操作を行うことを許可されているかを確認することも含む。

## authenticationの脆弱性パターン
- BruteForceの対策が甘いパターン
- 認証ロジックが甘いパターン

# Vulnerabilities in password-based login
## lab: username-enumeration-via-different-responses
https://portswigger.net/web-security/authentication/password-based/lab-username-enumeration-via-different-responses

提供されたUsername ListとPassword Listを使ってBrute Forceでログインを試みる問題。
BurpSuiteのIntruderの使い方が練習できる。

#Intruder を使って

![[Pasted image 20220502094844.png]]



# Vulnerabilities in multi-factor authentication
# Vulnerabilities in other authentication mechanisms
# Vulnerabilities in third-party authentication mechanisms

# Preventing attacks on your own authentication mechanisms
