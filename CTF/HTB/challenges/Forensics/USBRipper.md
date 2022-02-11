# 問題

USBイベントログのzipファイルが提供されている。
```
There is a sysadmin, who has been dumping all the USB events on his Linux host all the year... Recently, some bad guys managed to steal some data from his machine when they broke into the office. Can you help him to put a tail on the intruders? Note: once you find it, "crack" it
```

# zipを解析する

zipのパスワードをまずは解析する。

```text
$ zip2john USB_Ripper.zip  >USB_Ripper.zip.hash
$ john --wordlist=/usr/share/wordlists/rockyou.txt USB_Ripper.zip.hash
Using default input encoding: UTF-8
Loaded 1 password hash (PKZIP [32/64])
Will run 4 OpenMP threads
Press 'q' or Ctrl-C to abort, almost any other key for status
0g 0:00:00:03 DONE (2022-02-11 01:58) 0g/s 3834Kp/s 3834Kc/s 3834KC/s !jonaluz28!..*7!Vamos!
Session completed
```
