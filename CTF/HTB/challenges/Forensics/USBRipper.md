# 問題

USBイベントログのzipファイルが提供されている。
```
There is a sysadmin, who has been dumping all the USB events on his Linux host all the year... Recently, some bad guys managed to steal some data from his machine when they broke into the office. Can you help him to put a tail on the intruders? Note: once you find it, "crack" it
```

# 解析する

auth.jsonに許可されたUSBデバイスのシリアル番号が記載されていて、
syslog内には許可されていないシリアル番号があるはず・・・という考え方でログ解析をする。

syslog内のsort済みシリアル番号と、auth.json内のsort済みシリアル番号をdiffを取ると、syslogだけ"71DF5A33EFFDEA5B1882C9FBDC1240C6"という謎のシリアル番号が含まれていた。

フラグかな？と思ったが違ったので、
googleで"71DF5A33EFFDEA5B1882C9FBDC1240C6"を検索するとMD5のレインボーテーブルサイトがヒットしたので、Decodeしたら"mychemicalromance"と分かった。

```text

$ cat syslog | grep SerialNumber: > syslog.txt
$ cat syslog.txt| awk '{print $11}' |sort >syslog_serial.txt  

$ cat auth.json| jq '.serial[]'|   sed 's/^.*"\(.*\)".*$/\1/' | sort > auth_serial.txt

$ diff -u auth_serial.txt syslog_serial.txt
--- auth_serial.txt     2022-02-11 02:52:19.115709663 -0500
+++ syslog_serial.txt       2022-02-11 02:44:32.513189047 -0500
@@ -1,4 +1,3 @@
-0C09754B3AB54EC3581DA83B287685B2
 10004BFF64FBCBAEFE4E94F4F2
 10007A42718A6941E0A0C481
 1000A6EE84AF751EC0F6253E0A302A5
@@ -68765,6 +68764,7 @@
 71DDA287723D349049CF77BF
 71DF44A6DC78E51C7A67A9AF783
 71DF4849819CE2604B55CB8
+71DF5A33EFFDEA5B1882C9FBDC1240C6
 71E014330532DE9AB56BE9D19
 71E083DFE8BA7F4A49E300F
 71E0A2B4894538D0118044CF3
```

