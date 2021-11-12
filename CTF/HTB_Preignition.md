# Machine - Preignition

イントロのマシン

WEBのマシン。


## dir busting

web enumerationでディレクトリを探索すること。
最重要スキルとのこと。

ツールとしては、gobusterが有名。

## port scan

ポート3389は、WindowsのRDPサービス

```text
┌─[✗]─[htb-meruneru@htb-4ygdk8b8dx]─[~]
└──╼ $nmap -sV -sC -Pn 10.129.185.121
Host discovery disabled (-Pn). All addresses will be marked 'up' and scan times will be slower.
Starting Nmap 7.91 ( https://nmap.org ) at 2021-11-12 14:48 UTC
Nmap scan report for 10.129.185.121
Host is up (0.078s latency).
Not shown: 999 closed ports
PORT   STATE SERVICE VERSION
80/tcp open  http    nginx 1.14.2
|_http-server-header: nginx/1.14.2
|_http-title: Welcome to nginx!

Service detection performed. Please report any incorrect results at https://nmap.org/submit/ .
Nmap done: 1 IP address (1 host up) scanned in 9.82 seconds


```

## Access

Administratorとして、RDPでログインできる。
下記コマンドでWindows画面が出てきてflag.txtがある。

```text
┌─[htb-meruneru@htb-4ygdk8b8dx]─[~]
└──╼ $xfreerdp /v:10.129.185.113 /cert:ignore /u:Administrator


```
