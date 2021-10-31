# GeekPractice DFS

解いた問題の備忘録

2辺連結グラフ、強連結グラフ、非巡回グラフ、トポロジカル順序を調べる

DFSは探索中のノードしか持ってないので、メモリ的にはいいけど、最短経路を求めるのには向いてない。(全部探索完了しないと最短か分からないため)

-------

## DFS of Graph

[問題](https://practice.geeksforgeeks.org/problems/depth-first-traversal-for-a-graph/1)

```mermaid
graph TD;

0-->1;
0-->2;
0-->3;
2-->4;
```

OUTPUT: 0 1 2 4 3

### 自分の解法

何故か問題のC言語設定とC++設定で関数名が違う不具合があり、躓いた。
また、変数Vが現在着目しているノードだと思ったけど違ったし、dfsOfGraph()の戻り値の解釈も間違っていた。あと、たぶん問題文の図は間違っている。

変数Vは、ノード数なことに注意。また、訪れた順にvectorにpush_backしたモノがdfsOfGraph()の計算結果であることにも注意。(Mainでそれを出力している)

vectorの配列という見慣れない型を使う必要があった。
```adj[4]```の型が```vector<int>```と理解すれば、単なる2重ベクタか。
```for(int j: adj[current])```で各値にアクセスできるのも納得。

```cpp
class Solution {
  public:
    
    void dfsUtil(int current, vector<int> adj[], bool visited[], vector<int>& res){
        if(visited[current])return;
        visited[current]=true;
        
        res.push_back(current);
        for(int j: adj[current]){
            if(!visited[j]){
                dfsUtil(j, adj, visited, res);
            }
        }
    }
    
    // Function to return a list containing the DFS traversal of the graph.
    vector<int> dfsOfGraph(int V, vector<int> adj[]) {
        bool visited[V];
        memset(visited, false, sizeof(visited));
        
        vector<int> res;
        for(int i=0; i<V; i++){
            if(visited[i])continue;
            
            dfsUtil(i, adj, visited, res);
        }
        return res;
    }
};

// { Driver Code Starts.
int main() {
    int tc;
    cin >> tc;
    while (tc--) {
        int V, E;
        cin >> V >> E;

        vector<int> adj[V];

        for (int i = 0; i < E; i++) {
            int u, v;
            cin >> u >> v;
            adj[u].push_back(v);
            adj[v].push_back(u);
        }
        // string s1;
        // cin>>s1;
        Solution obj;
        vector<int> ans = obj.dfsOfGraph(V, adj);
        for (int i = 0; i < ans.size(); i++) {
            cout << ans[i] << " ";
        }
        cout << endl;
    }
```
