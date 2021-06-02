## Qtインストール

```
DEBU[0196] Execute                                       _func=RunCmd cmd="go env GOMOD" dir= env= name=GOMOD
DEBU[0196] running cgoTemplate                           mode=1 module=moc path=/Users/meruneru/go/src/github.com/therecipe/qt/internal/binding/runtime pkg=runtime target=darwin
DEBU[0196] Execute                                       _func=RunCmd cmd="/Users/meruneru/Qt/5.15.2/clang_64/bin/moc /Users/meruneru/go/src/github.com/therecipe/qt/internal/binding/runtime/moc.cpp -o /Users/meruneru/go/src/github.com/therecipe/qt/internal/binding/runtime/moc_moc.h" dir= env= name="run moc"
DEBU[0196] Execute                                       _func=RunCmd cmd="go env GOMOD" dir= env= name=GOMOD
DEBU[0196] Execute                                       _func=RunCmdOptional cmd="/Users/meruneru/Qt/5.15.2/clang_64/bin/qmake -nocache -nodepend -nomoc -norecursive -o Mfile ../runtime.pro -spec macx-clang CONFIG+=x86_64 CONFIG+=release CONFIG-=declarative_debug CONFIG-=qml_debug" dir=/Users/meruneru/go/src/github.com/therecipe/qt/internal/binding/runtime env= name="run qmake for darwin on darwin"
DEBU[0197] saved file len(1955) /Users/meruneru/go/src/github.com/therecipe/qt/internal/binding/runtime/moc_cgo_darwin_darwin_amd64.go 
INFO[0197] running: 'qtsetup install darwin' [docker=false] [vagrant=false] 
DEBU[0197] Execute                                       _func=RunCmd cmd="go env GOMOD" dir= env= name=GOMOD
INFO[0198] installing full qt/core                      
DEBU[0198] Execute                                       _func=RunCmdOptionalError cmd="go install -p 4 -v github.com/therecipe/qt/core" dir= env="OLDPWD=/Users/meruneru/Qt QT_VERSION=5.15.2 GOOS=darwin DISPLAY=/private/tmp/com.apple.launchd.0EkbuhBlxM/org.xquartz:0 TERM_SESSION_ID=DABD11B5-81F9-46ED-BF9A-CFD05524CF00 SHLVL=1 GOROOT=/usr/local/Cellar/go/1.15.8/libexec SHELL=/bin/zsh GO111MODULE=off GOPATH=/Users/meruneru/go SSH_AUTH_SOCK=/private/tmp/com.apple.launchd.70W2ijfUCG/Listeners XPC_SERVICE_NAME=0 QT_API=5.13.0 CGO_ENABLED=1 LANG=ja_JP.UTF-8 GOARCH=amd64 TMPDIR=/var/folders/g6/d6d_1dns2kz95lcnl0lcblrh0000gn/T/ HOME=/Users/meruneru LOGNAME=meruneru TERM=xterm-256color _=/Users/meruneru/go/bin/qtsetup PATH=/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin:/usr/local/go/bin:/opt/X11/bin:/Library/Apple/usr/bin:/Applications/Wireshark.app/Contents/MacOS:/Users/meruneru/.pub-cache/bin:/Users/meruneru/.cargo/bin:/Users/meruneru/.nodebrew/current/bin:/usr/local/go/bin:/Users/meruneru/go/bin:/usr/local/opt/llvm/bin __CFBundleIdentifier=com.apple.Terminal TERM_PROGRAM_VERSION=440 PWD=/Users/meruneru XPC_FLAGS=0x0 TERM_PROGRAM=Apple_Terminal USER=meruneru QT_DIR=/Users/meruneru/Qt" name="install core"
DEBU[0212] failed to run command                         _func=RunCmdOptionalError cmd="go install -p 4 -v github.com/therecipe/qt/core" dir= env="OLDPWD=/Users/meruneru/Qt QT_VERSION=5.15.2 GOOS=darwin DISPLAY=/private/tmp/com.apple.launchd.0EkbuhBlxM/org.xquartz:0 TERM_SESSION_ID=DABD11B5-81F9-46ED-BF9A-CFD05524CF00 SHLVL=1 GOROOT=/usr/local/Cellar/go/1.15.8/libexec SHELL=/bin/zsh GO111MODULE=off GOPATH=/Users/meruneru/go SSH_AUTH_SOCK=/private/tmp/com.apple.launchd.70W2ijfUCG/Listeners XPC_SERVICE_NAME=0 QT_API=5.13.0 CGO_ENABLED=1 LANG=ja_JP.UTF-8 GOARCH=amd64 TMPDIR=/var/folders/g6/d6d_1dns2kz95lcnl0lcblrh0000gn/T/ HOME=/Users/meruneru LOGNAME=meruneru TERM=xterm-256color _=/Users/meruneru/go/bin/qtsetup PATH=/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin:/usr/local/go/bin:/opt/X11/bin:/Library/Apple/usr/bin:/Applications/Wireshark.app/Contents/MacOS:/Users/meruneru/.pub-cache/bin:/Users/meruneru/.cargo/bin:/Users/meruneru/.nodebrew/current/bin:/usr/local/go/bin:/Users/meruneru/go/bin:/usr/local/opt/llvm/bin __CFBundleIdentifier=com.apple.Terminal TERM_PROGRAM_VERSION=440 PWD=/Users/meruneru XPC_FLAGS=0x0 TERM_PROGRAM=Apple_Terminal USER=meruneru QT_DIR=/Users/meruneru/Qt" error="exit status 2" name="install core"
github.com/therecipe/qt/core
# github.com/therecipe/qt/core
core.cpp:159:10: fatal error: 'QScriptExtensionPlugin' file not found

github.com/therecipe/qt/core
# github.com/therecipe/qt/core
core.cpp:159:10: fatal error: 'QScriptExtensionPlugin' file not found

ERRO[0212] failed to install 'core'; aborting setup     
meruneru@[22:31:47]:~% 

```

![[Pasted image 20210509224258.png]]