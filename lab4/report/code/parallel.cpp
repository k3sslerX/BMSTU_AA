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