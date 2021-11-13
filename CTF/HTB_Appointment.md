# Machine - Appointment

イントロのマシン

SQLのマシン。


## OWASP

[OWASP Top 10 Web Application Security Risks](https://owasp.org/www-project-top-ten/) にWebの攻撃カテゴリがまとまっている。

## port scan

ポート80は、HTTPサーバ。
ポート443はHTTPSだが、開いてない。

```text
mqqq $nmap -sV -sC -Pn 10.129.182.193
Host discovery disabled (-Pn). All addresses will be marked 'up' and scan times will be slower.
Starting Nmap 7.91 ( https://nmap.org ) at 2021-11-12 23:20 UTC
Nmap scan report for 10.129.182.193
Host is up (0.078s latency).
Not shown: 999 closed ports
PORT   STATE SERVICE VERSION
80/tcp open  http    Apache httpd 2.4.38 ((Debian))
|_http-server-header: Apache/2.4.38 (Debian)
|_http-title: Login

Service detection performed. Please report any incorrect results at https://nmap.org/submit/ .
Nmap done: 1 IP address (1 host up) scanned in 10.15 seconds


```

## Enumulation

gobusterで探索すると、admin.phpが見つかった。
なお、wordlistがどこにあるか最初は分からなったが、locateコマンドで探した。


```text

```

## Access

ブラウザで```http://10.129.185.121/admin.php```にアクセス。
ID/PWはadminで入ると、フラグが表示されていた。