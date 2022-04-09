# core出力の設定
出力サイズを無制限にする
```
$ ulimit -c unlimited 
```

coreファイルの名前を変更しておく
https://zenn.dev/blackengineer/articles/9c60cdfbc96bf1b769da

core_<生成時刻>_プロセス名
```
$ cat /proc/sys/kernel/core_pattern
$ sudo sysctl -w kernel.core_partetn=core_%t_%e
```


# coreを見る

```bash
$ hexdump -v -C coregasm
```

![[Pasted image 20220409181845.png]]


面白いサイト
https://raintrees.net/projects/a-painter-and-a-black-cat/wiki/CTF_Binary


///time for core///