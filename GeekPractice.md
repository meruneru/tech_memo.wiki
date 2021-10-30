# GeekPractice

解いた問題の備忘録

## Detect Loop in linked List

[問題](https://practice.geeksforgeeks.org/problems/detect-loop-in-linked-list/1)
ListがLoopしてたらTrue, LoopしてなければFalseを返す関数を作る。

### 素朴な解法

問題のNが最大でも$10^4$だったので、nextを何回たどれるかで判定した。

```cpp
class Solution
{
    public:
    //Function to check if the linked list has a loop.
    bool detectLoop(Node* head)
    {
        if(head->next==NULL){
            return false; //no Loop
        }

        Node* node=head;
        int cnt = 0;
        while(1){
            if(node==NULL){
                return false;
            }
            if(cnt>10000){
                break;
            }
            node=node->next;
            cnt++;
        }
        return true;
    }
};
```

### 改善案

辿ったノードのアドレスを保存していき、
同じアドレスを保存する場合は、Loopと判断する。

