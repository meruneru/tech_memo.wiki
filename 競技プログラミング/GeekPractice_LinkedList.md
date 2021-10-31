# GeekPractice

解いた問題の備忘録

-------

## Detect Loop in linked List

[問題](https://practice.geeksforgeeks.org/problems/detect-loop-in-linked-list/1)

ListがLoopしてたらTrue, LoopしてなければFalseを返す関数を作る。

### 自分の解法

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

### 正攻法

辿ったノードのアドレスを保存していき、
同じアドレスを保存する場合は、Loopと判断する。

#### std::unordered_setとstd::setの違い

std::setはinsertするたびに並び替えを行うが、std::unordered_setは並び替えない。
順番を意識する必要がない場合は、unordered_setの方が早くていい。

```cpp
#include <unordered_set>
class Solution
{
    public:
    //Function to check if the linked list has a loop.
    bool detectLoop(Node* head)
    {
        std::unordered_set<Node*> h;
        Node* node=head;
        while(node){
            if(h.find(node) != h.end()){
                return true; // Already saved because of loop
            }
            h.insert(node);
            
            node=node->next;
        }
        return false;
    }
};

```

------

## Quick Sort on Linked List

[問題](https://practice.geeksforgeeks.org/problems/quick-sort-on-linked-list/1/?category[]=Linked%20List&category[]=Linked%20List&problemStatus=unsolved&difficulty[]=1&page=1&query=category[]Linked%20ListproblemStatusunsolveddifficulty[]1page1category[]Linked%20List)

### 自分の解法

QuickSortを実装しなさいという問題だが、LinkedListは先頭からノードを辿るしかできず、ランダムアクセスが$O(1)$でできない。

そのため、LinkedListのdataだけ取り出して、std::sortで並び替えて再度セットした。

```std::sort```は優秀で、常に```O(NlogN)```のようだ。
QuickSortの改良版であるイントロソートが使われているらしい。
[std::sortのリファレンス 備考](https://cpprefjp.github.io/reference/algorithm/sort.html)

```cpp
#include<vector>
#include<algorithm>
//you have to complete this function
void quickSort(struct node **headRef) {
    std::vector<int> v;
    
    struct node* current=*headRef;
    while(current){
        v.push_back(current->data);
        current=current->next;
    }
    std::sort(v.begin(), v.end());
    current=*headRef;
    for(size_t i=0; i<v.size(); i++){
        current->data = v[i];
        current=current->next;
    }
}
```

### 正攻法

解答を見ると下記リンクのみが記載されていた。
やはり、きちんとQuicksortを実装すべきだったようだ。
[QuickSort on Singly Linked List](https://www.geeksforgeeks.org/quicksort-on-singly-linked-list/)