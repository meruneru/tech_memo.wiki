# GeekPractice DFS

解いた問題の備忘録

## DFS of Graph

[問題](https://practice.geeksforgeeks.org/problems/depth-first-traversal-for-a-graph/1)



### 自分の解法

問題のNが最大でも$10^4$だったので、nextを何回たどれるかで判定した。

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
