#include <bits/stdc++.h>
#include <ext/pb_ds/assoc_container.hpp>
#include <ext/pb_ds/tree_policy.hpp>
using namespace __gnu_pbds;
using namespace std;
struct custom_hash
{
    static uint64_t splitmix64(uint64_t x)
    {
        x += 0x9e3779b97f4a7c15;
        x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9;
        x = (x ^ (x >> 27)) * 0x94d049bb133111eb;
        return x ^ (x >> 31);
    }
    size_t operator()(uint64_t x) const
    {
        static const uint64_t FIXED_RANDOM = chrono::steady_clock::now().time_since_epoch().count();
        return splitmix64(x + FIXED_RANDOM);
    }
};

typedef tree<int, null_type, less<int>, rb_tree_tag, tree_order_statistics_node_update> indexed_set;
typedef tree<int, null_type, less_equal<int>, rb_tree_tag, tree_order_statistics_node_update> indexed_multiset;

typedef tree<pair<int, int>, null_type, less<pair<int, int>>, rb_tree_tag, tree_order_statistics_node_update> indexed_set_p;
typedef tree<pair<int, int>, null_type, less_equal<pair<int, int>>, rb_tree_tag, tree_order_statistics_node_update> indexed_multiset_p;

typedef tree<long long, null_type, less<long long>, rb_tree_tag, tree_order_statistics_node_update> indexed_set_ll;
typedef tree<long long, null_type, less_equal<long long>, rb_tree_tag, tree_order_statistics_node_update> indexed_multiset_ll;

typedef tree<pair<long long, long long>, null_type, less<pair<long long, long long>>, rb_tree_tag, tree_order_statistics_node_update> indexed_set_p_ll;
typedef tree<pair<long long, long long>, null_type, less_equal<pair<long long, long long>>, rb_tree_tag, tree_order_statistics_node_update> indexed_multiset_p_ll;

typedef unsigned long long ull;
typedef pair<int, int> i2;
typedef long long ll;
typedef vector<int> vi;
typedef vector<vi> v2i;
typedef vector<i2> vi2;
typedef vector<vi2> v2i2;
typedef vector<ll> vll;
typedef vector<vll> v2ll;
typedef pair<ll, ll> ll2;
typedef vector<ll2> vll2;
typedef vector<vll2> v2ll2;

typedef struct Node
{
    vi2 robots;
    ll g;
    ll h;
    ll f() const { return g + h; }
} Node;

ll heuristic(vector<string> &maze, v2ll &dp, vi2 &robots)
{
    ll tot = 0;
    for (auto &[i, j] : robots)
    {
        ll res = dp[i][j];
        tot = max(tot, res);
    }
    // std::cout<<endl;
    // int ct = robots.size();
    return ll(tot);
}

v2i2 getNeighbors(vi2 cur, vector<string> &maze)
{
    int dirs[5] = {1, 0, -1, 0, 1};
    v2i2 neighbors;
    for (int k = 0; k < 4; k++)
    {
        vi2 neighbor = cur;
        for (int i = 0; i < cur.size(); i++)
        {
            int i2 = neighbor[i].first + dirs[k];
            int j2 = neighbor[i].second + dirs[k + 1];
            if (i2 < 0 || j2 < 0 || i2 >= maze.size() || j2 >= maze[0].size())
                continue;
            if (maze[i2][j2] == '#')
                continue;
            neighbor[i] = {i2, j2};
        }
        neighbors.push_back(neighbor);
    }
    return neighbors;
}

ll Astarbounded(vector<string> &maze, set<i2> &st, v2ll &dp, vi2 &init, ll bound)
{
    ll best = ll(1e9);
    // cout<<bound<<endl;
    auto cmp = [](const Node &A, const Node &B) -> bool
    {
        if (A.f() == B.f())
        {
            return A.h > B.h;
        }
        return A.f() > B.f();
    };
    priority_queue<Node, vector<Node>, decltype(cmp)> pq(cmp);
    ll h1 = heuristic(maze, dp, init);
    auto nd = Node{init, 0ll, h1};
    pq.push(nd);
    set<vi2> vis;
    // vis.insert({nd.robots});
    // queue<Node> nQ;
    // nQ.push(nd);
    while (!pq.empty())
    {
        auto nd = pq.top();
        pq.pop();
        if (vis.count(nd.robots))
            continue;
        vis.insert(nd.robots);
        // cout<<nd.f()<<" "<<nd.g<<" "<<nd.h<<" "<<bound<<endl;
        if (nd.f() > bound)
        {
            break;
        }
        if (nd.h >= best)
            break;
        if (nd.h == 0ll)
        {
            best = min(best, nd.g);
            continue;
        }
        auto neighbors = getNeighbors(nd.robots, maze);
        for (auto &neighbor : neighbors)
        {
            // std::cout<<(neighbor == init)<<endl;
            if (vis.count(neighbor))
                continue;
            ll hnew = heuristic(maze, dp, neighbor);
            pq.push({Node{neighbor, nd.g + 1, hnew}});
        }
    }
    return best;
}

v2ll bfsprec(set<i2> &shelters, vector<string> &maze)
{
    ll n = maze.size(), m = maze[0].size();
    v2ll dp(n, vll(m, 1e9));
    queue<i2> q;
    for (auto &[i, j] : shelters)
    {
        dp[i][j]=0;
        q.push({i + j * n, 0ll});
    }
    int dirs[5] = {1, 0, -1, 0, 1};
    while (!q.empty())
    {
        auto fr = q.front();
        q.pop();
        int ii = fr.first % n, jj = fr.first / n;
        for (int k = 0; k < 4; k++)
        {
            int i2 = ii + dirs[k], j2 = jj + dirs[k + 1];
            if (i2 < 0 || j2 < 0 || i2 >= n || j2 >= m)
                continue;
            if (dp[i2][j2] != ll(1e9))
                continue;
            if (maze[i2][j2] == '#')
                continue;
            dp[i2][j2] = fr.second + 1;
            q.push({i2 + j2 * n, dp[i2][j2]});
        }
    }
    return dp;
}

ll solveMaze(vector<string> &maze)
{
    set<i2> st;
    vi2 init;
    for (int i = 0; i < maze.size(); i++)
    {
        for (int j = 0; j < maze[0].size(); j++)
        {
            if (maze[i][j] == '@')
            {
                init.push_back({i, j});
            }
            else if (maze[i][j] == 'S')
            {
                st.insert({i, j});
            }
        }
    }
    auto dp = bfsprec(st, maze);
    ll best = ll(1e9);
    ll bound = 1;
    while (best >= ll(1e9))
    {
        best = Astarbounded(maze, st, dp, init, bound);
        bound++;
    }
    return best;
}

void solve(int in)
{
    vector<vector<string>> mazes;
    vector<string> maze;
    string line;
    while (getline(cin, line))
    {
        if (line == "")
        {
            mazes.push_back(maze);
            maze.clear();
        }
        else
            maze.push_back(line);
    }
    if (!maze.empty())
        mazes.push_back(maze);
    // for(auto&mz:mazes) {
    //     for(auto&ln:mz)std::cout<<ln<<endl;
    //     std::cout<<endl;
    // }
    ll p = 1ll;
    for (auto &maz : mazes)
    {
        ll X = solveMaze(maz);
        std::cout << "Maze result " << X << endl;
        p *= X;
    }
    std::cout << "Answer: " << p << endl;
}
int main()
{
    if (std::freopen("input.txt", "r", stdin) == nullptr)
    {
        std::cerr << "Error opening file for redirection." << std::endl;
        return 0;
    }
    // if (std::freopen("output.txt", "w", stdout) == nullptr)
    // {
    //     std::cerr << "Error opening file for redirection." << std::endl;
    //     return 0;
    // }
    ios::sync_with_stdio(0);
    cin.tie(0);
    std::cout.tie(0);
    int t = 1;
    while (t > 0)
    {
        solve(t);
        t--;
    }
    return 0;
}