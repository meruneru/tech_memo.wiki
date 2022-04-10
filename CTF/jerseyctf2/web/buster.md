# サブディレクトリを探す

```
$ gobuster dir -u https://jerseyctf.xyz -w /usr/share/wordlists/dirbuster/directory-list-2.3-small.txt -o gobuster.txt
```

成功したモノだけを抽出する

```
$ cat gobuster.txt| grep "Status: 200" > only200.txt 
```

```
┌──(kali㉿kali)-[~/…/ctf/jerseyctf2/web/buster]
└─$ awk ' {print $1}' ./only200.txt | xargs -i curl -X GET https://jerseyctf.xyz{}
Welcome to images!
Welcome to new!
Welcome to 08!
Welcome to support!
Welcome to events!
Welcome to press!
Welcome to 16!
Welcome t
```