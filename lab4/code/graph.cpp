#include "graph.h"
#include <algorithm>
#include <atomic>
#include <fstream>
#include <iostream>
#include <sstream>
#include <thread>
#include <unordered_set>

void Graph::readGraph(const std::string &filename) {
  std::ifstream file(filename);
  if (!file.is_open()) {
    std::cerr << "Error: Cannot open file " << filename << std::endl;
    return;
  }

  std::string line;
  int line_count = 0;

  while (std::getline(file, line)) {
    line_count++;

    if (line.empty() || line[0] == '#' || line.find("graph") == 0 ||
        line.find("digraph") == 0) {
      continue;
    }

    if (line.find("}") != std::string::npos) {
      break;
    }

    size_t pos = line.find("--");
    if (pos != std::string::npos) {
      try {
        std::string u_str = line.substr(0, pos);

        u_str.erase(std::remove_if(u_str.begin(), u_str.end(),
                                   [](unsigned char c) {
                                     return std::isspace(c) || c == ';';
                                   }),
                    u_str.end());

        std::string v_str = line.substr(pos + 2);
        v_str.erase(std::remove_if(v_str.begin(), v_str.end(),
                                   [](unsigned char c) {
                                     return std::isspace(c) || c == ';';
                                   }),
                    v_str.end());

        if (!u_str.empty() && !v_str.empty()) {
          int u = std::stoi(u_str);
          int v = std::stoi(v_str);

          int max_vertex = std::max(u, v);
          if (max_vertex >= static_cast<int>(adj_list.size())) {
            adj_list.resize(max_vertex + 1);
          }

          adj_list[u].push_back(v);
          adj_list[v].push_back(u);
        }
      } catch (const std::exception &e) {
        std::cerr << "Error parsing line " << line_count << ": " << line
                  << " - " << e.what() << std::endl;
      }
    }
  }
}

int Graph::countEdges() const {
  int edge_count = 0;
  for (const auto &neighbors : adj_list) {
    edge_count += neighbors.size();
  }
  return edge_count / 2;
}

std::vector<std::pair<int, int>> Graph::sequentialBFS() {
  std::vector<std::pair<int, int>> result(adj_list.size());
  for (size_t i = 0; i < adj_list.size(); ++i) {
    int direct_neighbors = static_cast<int>(adj_list[i].size());
    std::unordered_set<int> distance2;

    for (int neighbor : adj_list[i]) {
      for (int second_neighbor : adj_list[neighbor]) {
        if (second_neighbor != static_cast<int>(i)) {
          bool is_direct_neighbor = false;
          for (int direct : adj_list[i]) {
            if (direct == second_neighbor) {
              is_direct_neighbor = true;
              break;
            }
          }
          if (!is_direct_neighbor) {
            distance2.insert(second_neighbor);
          }
        }
      }
    }
    result[i] = {direct_neighbors, static_cast<int>(distance2.size())};
  }
  return result;
}

std::vector<std::pair<int, int>> ParallelGraph::parallelBFS(int num_threads) {
  std::vector<std::pair<int, int>> result(adj_list.size());
  std::vector<std::thread> threads;
  std::atomic<int> current_index{0};

  auto worker = [&]() {
    while (true) {
      int i = current_index++;
      if (i >= static_cast<int>(adj_list.size()))
        break;

      int direct_neighbors = static_cast<int>(adj_list[i].size());
      std::unordered_set<int> distance2;

      for (int neighbor : adj_list[i]) {
        for (int second_neighbor : adj_list[neighbor]) {
          if (second_neighbor != i) {
            bool is_direct_neighbor = false;
            for (int direct : adj_list[i]) {
              if (direct == second_neighbor) {
                is_direct_neighbor = true;
                break;
              }
            }
            if (!is_direct_neighbor) {
              distance2.insert(second_neighbor);
            }
          }
        }
      }
      result[i] = {direct_neighbors, static_cast<int>(distance2.size())};
    }
  };

  for (int t = 0; t < num_threads; ++t) {
    threads.emplace_back(worker);
  }
  for (auto &t : threads) {
    t.join();
  }
  return result;
}