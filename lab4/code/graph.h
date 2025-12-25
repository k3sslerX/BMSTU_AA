#ifndef GRAPH_H
#define GRAPH_H

#include <string>
#include <utility>
#include <vector>

class Graph {
public:
  std::vector<std::vector<int>> adj_list;

  void readGraph(const std::string &filename);
  std::vector<std::pair<int, int>> sequentialBFS();
  int countEdges() const;
};

class ParallelGraph : public Graph {
public:
  std::vector<std::pair<int, int>> parallelBFS(int num_threads);
};

#endif // GRAPH_H