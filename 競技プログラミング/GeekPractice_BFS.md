# GeekPractice BFS

解いた問題の備忘録

[参考: Graph Traversal: Breadth-First Search](https://afteracademy.com/blog/graph-traversal-breadth-first-search)

#### Application of BFS

2部グラフ(隣接するノードを2色だけで異なる色に塗れるか)、連結成分(連結しているノード数はいくつか)、およびグラフに存在する最短経路を調べます。
ただし、重み付きグラフの最短経路はBFSではなく、ダイクストラ法を使う必要がある。

-   **Shortest Path:** When you are dealing with the unweighted graph i.e. there is no weight on the edges of the graph, then the shortest path from one node to other can be found by using BFS.
-   **Neighbour places:** While finding some nearest hotel or something else, the GPS of your phone can use BFS for finding the neighbouring nodes.
-   **Cycle detection:** BFS can be used to detect cycles in a graph. This is possible because in BFS we are maintaining a list of visited nodes.
-   **Crawlers:** The crawlers in search engine use BFS for directing one page to another. For example, if you are at some page p1 and the page p1 is having the link of page p2 and page p3, then page p2 and p3 are the neighbours of page p1. So, here BFS can be used to crawl the neighbouring pages.
-   **Finding nodes connected to a particular node:** You can find all the nodes connected to a particular node by using the Breadth-First Search.
-   **Route finding:** BFS can be used to find if there is a route between two cities or not. Here, the cities are the nodes of the graph and the path between these cities are the edges of the graph.

------

## Knight Walk

[問題](https://practice.geeksforgeeks.org/problems/knight-walk4521/1)

チェス盤のあるセルからあるセルまでの最短経路を求める問題。
(x, y)をノードと捉えると、グラフ問題として考えることができる。

重みなしグラフなので最短経路を求めるには、BFSを適用すると都合がよい。
(DFSを使ってしまうと、全ての探索を完了しないと、どのパスが最短なのか判断できない。)

幅優先探索を実装するには、新しいノードを訪れるたびに、そのノードから今後探索したい場所を一気にキューに詰め込むと良い。

キューの先頭から一つづつ処理していくため、グラフ的に考えると、同じ高さのノード順に処理されることになる。(キューへの登録だけ先にして、処理は後からということ)

```cpp
// https://www.geeksforgeeks.org/minimum-steps-reach-target-knight/?ref=lbp
struct Cell{
    int x, y;
    int dist;
    
    Cell(int x, int y, int dist)
        :x(x),y(y),dist(dist){
            ;
        }
};

class Solution {
public:
    int dir[8][2] = {{2,1},{2,-1},{1,-2},{-1,-2},{-2,1},{-2,-1},{-1,2},{1,2}};
	
	int minStepToReachTarget(vector<int>&KnightPos, vector<int>&TargetPos, int N){
	    vector<vector<bool>> visited(N+1, vector<bool>(N+1, false));
        
        queue<Cell> q;
        
        q.push(Cell(KnightPos[0], KnightPos[1], 0));
        visited[KnightPos[0]][KnightPos[1]] = true;
        
        while(!q.empty()){
            Cell t = q.front();
            q.pop();
            
            if(TargetPos[0]==t.x && TargetPos[1]==t.y){
                return t.dist;
            }
            
            for(int i=0; i<8; i++){
                int x_ = t.x + dir[i][0];
                int y_ = t.y + dir[i][1];
                if(x_>=1 && y_>=1 && x_<=N && y_<=N && visited[x_][y_]==false){
                    q.push(Cell(x_, y_, t.dist+1));
                    visited[x_][y_] = true;
                }
            }
        }    	 
	}       
};
```

-----
## BFS of Graph

[問題](https://practice.geeksforgeeks.org/problems/bfs-traversal-of-graph/1/)

```cpp
    vector<int> bfsOfGraph(int V, vector<int> adj[]) {
        // Code here
        queue<int> q;
        q.push(0);
        
        vector<int> res;
        vector<bool> visit(V+1, false);
        visit[0]=true;

        while(!q.empty()){
            int index = q.front();
            res.push_back(index);
            q.pop();
            
            for(auto i: adj[index]){
                if(visit[i])continue;
            
                q.push(i);
                visit[i]=true;
            }
        }
        return res;
    }
```

-----
## Word Ladder 1

[問題](https://practice.geeksforgeeks.org/problems/word-ladder/1)

文字列リストの中から1文字違いのモノをQueueに詰めいき、BFSで同じ階づつみていく。

下記の図を書いていくと、DFSではなく、BFSで探索した方が早く見つかるのが分かると思う。

また、文字列リストの中から取り出すときに、1度使ったモノは使用済として覚えておくことで、繰り返し木に追加しないようする。

何回キューに詰め込んだか？という回数も合わせてキューに詰め込むのがポイントだと思う。

初期状態
```mermaid
graph TD;

der;
```

1回目
```mermaid
graph TD;

der-->des;
der-->dfr;
```

2回目
```mermaid
graph TD;

der-->des;
der-->dfr;
des-->dfs;
```

```cpp
    struct Node{
        string word;
        int cnt;
        Node(string word, int cnt):word(word), cnt(cnt){}
    };
	
    bool diff1(string& a, string& b){
        int cnt=0;
        if(a.length()!=b.length())return 0;
         
        for(int i=0; i<a.length(); i++){
            if(a[i]!=b[i]){
                cnt++;
            }
        }
        return cnt==1;
    }
	
    int wordLadderLength(string startWord, string targetWord, vector<string>& wordList) {
        queue<Node> q;
        q.push(Node(startWord, 1));
        
        map<string, bool> used;
        for(auto i: wordList){
            used[i]=false;
        }
        
        while(!q.empty()){
            Node n = q.front();
            q.pop();
            
            if(n.word==targetWord){
                return n.cnt;
            }
            
            for(auto i: wordList){
                if(used[i]==false && diff1(n.word, i)){
                    q.push(Node(i, n.cnt+1));
                    used[i]=true;
                }
            }
        }
    }
```