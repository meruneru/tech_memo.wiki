# "error: member access into incomplete type"というエラー

clang++でコンパイルした際に上記エラーが出力された。\
クラス定義が不完全な状態でオブジェクトにアクセスした際に出力される。

# 問題が起きた時のコード

一つのcppファイルに、複数クラスを定義すると、未完成のクラスにアクセスする状況が発生してしまう。

```
class Subject;

class Observer{
public:
...
    void update(){
        cout<<"Observer was notified update:"<<m_subject->getState()<< endl;
    }
private:
    unique_ptr<Subject> m_subject;
};

class Subject{
 ...
    int getState(void){
        return m_state;
    }
    int m_state;
    vector<Observer*> m_observers;
}
```

Observerクラスのupdate()にて、Subjectクラスにアクセスするところでコンパイルエラーとなっている。

```
<source>:17:57: error: member access into incomplete type 'Subject'
        cout<<"Observer was notified update:"<<m_subject->getState()<< endl;
      
```

# 問題が解決した時のコード

解決策は
[StackOverflow](https:g/stackoverflow.com/questions/19962812/error-member-access-into-incomplete-type-forward-declaration-of)
が参考になった。

問題となったupdate()の定義を、Subjectの定義よりも後ろに持っていけばいい。

```
class Subject;

class Observer{
public:
...
    void update();
private:
    unique_ptr<Subject> m_subject;
};

class Subject{
...
    int getState(void){
        return m_state;
    }
    int m_state;
    vector<Observer*> m_observers;
};

void Observer::update(){
    cout<<"Observer was notified update:"<<m_subject->getState()<< endl;
}
```