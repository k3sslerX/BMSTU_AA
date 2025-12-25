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