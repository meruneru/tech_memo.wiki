# KaliLinuxのDocker準備

```
meruneru@[1:26:56]:~% docker container ls      
CONTAINER ID   IMAGE     COMMAND   CREATED   STATUS    PORTS     NAMES
meruneru@[1:27:00]:~% docker run -itd kalilinux/kali-rolling 
01ea3d21bd236a1adb4459449db460f3da712d45d30bf13102af5d6930cb7c00
meruneru@[1:27:42]:~% docker container ls                    
CONTAINER ID   IMAGE                    COMMAND   CREATED         STATUS         PORTS     NAMES
01ea3d21bd23   kalilinux/kali-rolling   "bash"    3 seconds ago   Up 2 seconds             frosty_wozniak
meruneru@[1:27:45]:~% docker exec -it 01ea3d21bd23 /bin/bash

┌──(root💀01ea3d21bd23)-[/]
└─# apt-get update; apt-get install -y kali-linux-full
```