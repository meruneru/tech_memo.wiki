# Machine - Crocodile

イントロのマシン

#PHP #FTP の問題。 

## port scan

#ポート21 は #FTP サーバ、
#ポート80 は #httpd 

```text
┌──(kali㉿kali)-[~/htb/Crocodile]
└─$ nmap -sV -sC -Pn crocodile.htb                           
Host discovery disabled (-Pn). All addresses will be marked 'up' and scan times will be slower.
Starting Nmap 7.91 ( https://nmap.org ) at 2021-11-13 18:37 EST
Nmap scan report for crocodile.htb (10.129.69.212)
Host is up (0.18s latency).
Not shown: 998 closed ports
PORT   STATE SERVICE VERSION
21/tcp open  ftp     vsftpd 3.0.3
| ftp-anon: Anonymous FTP login allowed (FTP code 230)
| -rw-r--r--    1 ftp      ftp            33 Jun 08 10:58 allowed.userlist
|_-rw-r--r--    1 ftp      ftp            62 Apr 20  2021 allowed.userlist.passwd
| ftp-syst: 
|   STAT: 
| FTP server status:
|      Connected to ::ffff:10.10.15.162
|      Logged in as ftp
|      TYPE: ASCII
|      No session bandwidth limit
|      Session timeout in seconds is 300
|      Control connection is plain text
|      Data connections will be plain text
|      At session startup, client count was 3
|      vsFTPd 3.0.3 - secure, fast, stable
|_End of status
80/tcp open  http    Apache httpd 2.4.41 ((Ubuntu))
|_http-server-header: Apache/2.4.41 (Ubuntu)
|_http-title: Smash - Bootstrap Business Template
Service Info: OS: Unix

Service detection performed. Please report any incorrect results at https://nmap.org/submit/ .
Nmap done: 1 IP address (1 host up) scanned in 23.66 seconds

```

## Enumulation

問題文にPHPと書いてあったので、php拡張子を指定しみた。
```text
┌──(kali㉿kali)-[~/htb/Crocodile]
└─$ gobuster dir -x php -u crocodile.htb -w ~/wordlist/common.txt                                                                  1 ⨯
===============================================================
Gobuster v3.1.0
by OJ Reeves (@TheColonial) & Christian Mehlmauer (@firefart)
===============================================================
[+] Url:                     http://crocodile.htb
[+] Method:                  GET
[+] Threads:                 10
[+] Wordlist:                /home/kali/wordlist/common.txt
[+] Negative Status codes:   404
[+] User Agent:              gobuster/3.1.0
[+] Extensions:              php
[+] Timeout:                 10s
===============================================================
2021/11/13 19:10:24 Starting gobuster in directory enumeration mode
===============================================================
/.hta                 (Status: 403) [Size: 278]
/.hta.php             (Status: 403) [Size: 278]
/.htaccess            (Status: 403) [Size: 278]
/.htpasswd.php        (Status: 403) [Size: 278]
/.htaccess.php        (Status: 403) [Size: 278]
/.htpasswd            (Status: 403) [Size: 278]
/assets               (Status: 301) [Size: 315] [--> http://crocodile.htb/assets/]
/config.php           (Status: 200) [Size: 0]                                     
/css                  (Status: 301) [Size: 312] [--> http://crocodile.htb/css/]   
/dashboard            (Status: 301) [Size: 318] [--> http://crocodile.htb/dashboard/]
/fonts                (Status: 301) [Size: 314] [--> http://crocodile.htb/fonts/]    
/index.html           (Status: 200) [Size: 58565]                                    
/js                   (Status: 301) [Size: 311] [--> http://crocodile.htb/js/]       
/login.php            (Status: 200) [Size: 1577]                                     
/logout.php           (Status: 302) [Size: 0] [--> login.php]                        
/server-status        (Status: 403) [Size: 278]                                      
                                                                                     
===============================================================
2021/11/13 19:13:04 Finished
===============================================================

```

## Access

FTPに繋いでみる。

```text
┌──(kali㉿kali)-[~/htb/Crocodile]
└─$ ftp crocodile.htb                                                                                                            130 ⨯
Connected to crocodile.htb.
220 (vsFTPd 3.0.3)
Name (crocodile.htb:kali): anonymous
230 Login successful.
Remote system type is UNIX.
Using binary mode to transfer files.

ftp> ls
200 PORT command successful. Consider using PASV.
150 Here comes the directory listing.
-rw-r--r--    1 ftp      ftp            33 Jun 08 10:58 allowed.userlist
-rw-r--r--    1 ftp      ftp            62 Apr 20  2021 allowed.userlist.passwd
226 Directory send OK.

ftp> get allowed.userlist
local: allowed.userlist remote: allowed.userlist
200 PORT command successful. Consider using PASV.
150 Opening BINARY mode data connection for allowed.userlist (33 bytes).
226 Transfer complete.
33 bytes received in 0.00 secs (12.9372 kB/s)

ftp> get allowed.userlist.passwd
local: allowed.userlist.passwd remote: allowed.userlist.passwd
200 PORT command successful. Consider using PASV.
150 Opening BINARY mode data connection for allowed.userlist.passwd (62 bytes).
226 Transfer complete.
62 bytes received in 0.00 secs (34.8572 kB/s)

```

リストの中身をチェックする。

```text
┌──(kali㉿kali)-[~/htb/Crocodile]
└─$ cat allowed.userlist
aron
pwnmeow
egotisticalsw
admin
  
┌──(kali㉿kali)-[~/htb/Crocodile]
└─$ cat allowed.userlist.passwd 
root
Supersecretpassword1
@BaASD&9032123sADS
rKXM59ESxesUFHAd

```

良い感じのIDとパスワードがある。
これを使ってFTPでログインしてみても、良い情報は得られないとのこと。

ウェブにアクセス

## Webサイトのフレームワークを調べる

#Wappalyzer というブラウザプラグインで表示できる。
これでサーバ側にPHPを使っていることが分かるみたいだけど、
自分の環境ではなぜか表示できず。



