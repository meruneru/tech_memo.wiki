# Machine - Sequel

イントロのマシン

## port scan

#ポート3306 は #MySQL サーバのようだ。

```text
lq[htb-meruneru@htb-zs1gibg6pb]q[~]
mqqq $nmap -sV -sC -Pn 10.129.182.210
Host discovery disabled (-Pn). All addresses will be marked 'up' and scan times will be slower.
Starting Nmap 7.91 ( https://nmap.org ) at 2021-11-13 04:02 UTC
Nmap scan report for 10.129.182.210
Host is up (0.079s latency).
Not shown: 999 closed ports
PORT     STATE SERVICE VERSION
3306/tcp open  mysql?
| mysql-info:
|   Protocol: 10
|   Version: 5.5.5-10.3.27-MariaDB-0+deb10u1
|   Thread ID: 90
|   Capabilities flags: 63486
|   Some Capabilities: ODBCClient, Support41Auth, Speaks41ProtocolOld, InteractiveClient, SupportsTransactions, IgnoreSpaceBeforeParenthesis, SupportsCompression, DontAllowDatabaseTableColumn, LongColumnFlag, FoundRows, Speaks41ProtocolNew, ConnectWithDatabase, IgnoreSigpipes, SupportsLoadDataLocal, SupportsMultipleResults, SupportsMultipleStatments, SupportsAuthPlugins
|   Status: Autocommit
|   Salt: (nv&Wer2@(Hs*u12HTKZ
|_  Auth Plugin Name: mysql_native_password
|_ssl-cert: ERROR: Script execution failed (use -d to debug)
|_ssl-date: ERROR: Script execution failed (use -d to debug)
|_sslv2: ERROR: Script execution failed (use -d to debug)
|_tls-alpn: ERROR: Script execution failed (use -d to debug)
|_tls-nextprotoneg: ERROR: Script execution failed (use -d to debug)

Service detection performed. Please report any incorrect results at https://nmap.org/submit/ .
Nmap done: 1 IP address (1 host up) scanned in 203.11 seconds
```

## Enumulation

#gobuster で探索してみたが、怪しいフォルダやファイルは無かった。

```text
lq[htb-meruneru@htb-zs1gibg6pb]q[~]
mqqq $gobuster dir -u 10.129.182.193 -w /opt/useful/SecLists/Discovery/Web-Content/directory-list-2.3-small.txt
===============================================================
Gobuster v3.1.0
by OJ Reeves (@TheColonial) & Christian Mehlmauer (@firefart)
===============================================================
[+] Url:                     http://10.129.182.193
[+] Method:                  GET
[+] Threads:                 10
[+] Wordlist:                /opt/useful/SecLists/Discovery/Web-Content/directory-list-2.3-small.txt
[+] Negative Status codes:   404
[+] User Agent:              gobuster/3.1.0
[+] Timeout:                 10s
===============================================================
2021/11/13 01:16:54 Starting gobuster in directory enumeration mode
===============================================================
/images               (Status: 301) [Size: 317] [--> http://10.129.182.193/images/]
/css                  (Status: 301) [Size: 314] [--> http://10.129.182.193/css/]
/js                   (Status: 301) [Size: 313] [--> http://10.129.182.193/js/]
/vendor               (Status: 301) [Size: 317] [--> http://10.129.182.193/vendor/]
/fonts                (Status: 301) [Size: 316] [--> http://10.129.182.193/fonts/]

===============================================================
2021/11/13 01:28:24 Finished
===============================================================
```

## Access

ブラウザで```http://10.129.182.193```にアクセスするとログインページが開いた。
ID/PWにadminやrootやguest等を試してみたが入れず。

```text
admin:admin
guest:guest
user:user
root:root
administrator:password
```

### SQL Injection

username , passwordはサーバ側のPHP等で処理されてSQL DBからデータ取得できるかどうかでログイン成功/失敗を見ているのではないか？という推測すると、
#SQLInjection を試し見る。

下記のようなコードを想定して攻撃してみる。
```php
$sql="SELECT * FROM users WHERE username='$username' AND password='$password'";
```

selectで1件一致していればログイン成功とみなすロジックだったので、無事にログイン成功した。
ログイン画面にフラグがあった。
```text
username: admin '#
password: tekitou
```

