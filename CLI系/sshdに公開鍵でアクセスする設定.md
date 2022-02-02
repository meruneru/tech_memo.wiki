# やりたいこと
サーバ上でsshdが動作していて、そこにMacから公開鍵認証でSSHしたい。

1. クライアントであるMacで公開鍵、秘密鍵をssh-keygenで作成
2. サーバ上の.ssh/authorized_keysにクライアントの公開鍵を登録
3. クライアントから秘密鍵を使ってサーバにSSH接続
4. サーバ上の/etc/ssh/sshd_configでパスワードログイン禁止にする

# クライアントで公開鍵秘密鍵を生成
id_rsa(秘密鍵)、id_rsa.pub(公開鍵)を生成する。
```.ssh```ディレクトリはrootだけが触れるようにする。

```bash
$ ssh-keygen -t rsa
$ chmod 700 .ssh
$ ls .ssh/
id_rsa  id_rsa.pub
```

# 公開鍵をサーバに登録
サーバの```authorized_keys```に、クライアントで作成した```id_rsa.pub```のファイルの中身をそのままコピーする。

```bash
$ cd ~/.ssh  
$ touch authorized_keys  
$ chmod 600 authorized_keys
```

# クライアントから秘密鍵で接続

```bash
$ ssh -i .ssh/id_rsa username@RemoteIP
```

ただし、```-i .ssh/id_rsa```はファイル名やパスを変更しなければ省略可能。

# パスワードログイン禁止
設定ファイルを変更後、サービスを再起動すると適用される。
```bash
$ sudo vi /etc/ssh/sshd_config
...
PasswordAuthentication no

$ sudo systemctl restart sshd 
```



