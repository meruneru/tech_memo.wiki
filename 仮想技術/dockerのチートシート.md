# dockerのチートシート

## イメージの一覧取得

```
meruneru@[19:59:06]:~% docker images
REPOSITORY               TAG       IMAGE ID       CREATED        SIZE
<none>                   <none>    ed24c824f623   21 hours ago   48.8MB
kaliv1                   latest    dcde1c335fab   6 weeks ago    8.84GB
kalilinux/kali-rolling   latest    99b9a83a4c1e   6 weeks ago    125MB
```

## コンテナの一覧取得

```
eruneru@[19:59:03]:~% docker ps
CONTAINER ID   IMAGE                    COMMAND   CREATED         STATUS         PORTS      NAMES
066bead9f482   ed24c824f623             "sh"      6 minutes ago   Up 6 minutes   8081/tcp   boring_johnson
01ea3d21bd23   kalilinux/kali-rolling   "bash"    6 weeks ago     Up 6 weeks                frosty_wozniak
```

## イメージを作る

```docker build```でDockerfileからイメージを作ることができるが、
名前指定をする場合は```-t```を使う必要がある。

名前を指定しない場合は、イメージ一覧で```<none>```と表示される。

```
$ docker build  --force-rm=true . -t example:v1
```

イメージ作成途中に失敗するとゴミが生成されてしまうため、
```--force-rm=true```を付けておくと自動削除してくれる。

## イメージからコンテナを作る

```
meruneru@[20:21:27]:~/works/program/go_study/tcpprobe% docker run --entrypoint sh -it -d tcp
probe:0715


```

### その場限りのコンテナを使用する

### 明示的に終了させる必要があるコンテナを作成する

コンテナに接続する際にshを実行して繋げてexitしても、
コンテナは終了していない。

```
meruneru@[20:31:27]:~/works/program/go_study/tcpprobe% docker ps
CONTAINER ID   IMAGE                    COMMAND   CREATED         STATUS         PORTS      NAMES
a9233732b13e   tcpprobe:0715            "sh"      3 minutes ago   Up 3 minutes   8081/tcp   intelligent_johnson
01ea3d21bd23   kalilinux/kali-rolling   "bash"    6 weeks ago     Up 6 weeks                frosty_wozniak

meruneru@[20:31:30]:~/works/program/go_study/tcpprobe% docker exec -it a9233732b13e sh
/ # exit

meruneru@[20:31:49]:~/works/program/go_study/tcpprobe% docker ps                      
CONTAINER ID   IMAGE                    COMMAND   CREATED         STATUS         PORTS      NAMES
a9233732b13e   tcpprobe:0715            "sh"      3 minutes ago   Up 3 minutes   8081/tcp   intelligent_johnson
01ea3d21bd23   kalilinux/kali-rolling   "bash"    6 weeks ago     Up 6 weeks                frosty_wozniak

```

#### 明示的にコンテナを終了させる

## コンテナからイメージをリバースで作る

## コンテナからDockerfileをリバースで作る



```
meruneru@[20:12:52]:~/works/program/go_study/tcpprobe% docker ps             
CONTAINER ID   IMAGE                    COMMAND   CREATED          STATUS          PORTS      NAMES
066bead9f482   ed24c824f623             "sh"      19 minutes ago   Up 19 minutes   8081/tcp   boring_johnson
01ea3d21bd23   kalilinux/kali-rolling   "bash"    6 weeks ago      Up 6 weeks                 frosty_wozniak
meruneru@[20:12:57]:~/works/program/go_study/tcpprobe% docker stop 066bead9f482
066bead9f482
meruneru@[20:13:12]:~/works/program/go_study/tcpprobe% docker ps               
CONTAINER ID   IMAGE                    COMMAND   CREATED       STATUS       PORTS     NAMES
01ea3d21bd23   kalilinux/kali-rolling   "bash"    6 weeks ago   Up 6 weeks             frosty_wozniak
```

## dockerのファイル使用量を確認する

```
meruneru@[12:49:49]:~/program/c++% docker system df
TYPE            TOTAL     ACTIVE    SIZE      RECLAIMABLE
Images          2         1         507.2MB   495.8MB (97%)
Containers      4         0         0B        0B
Local Volumes   0         0         0B        0B
Build Cache     23        4         183MB     183MB
```