#include "graph.h"
#include <chrono>
#include <iomanip>
#include <iostream>
#include <string>
#include <thread>
#include <vector>

#define TESTS_AMOUNT 1000

void printUsage(const std::string &programName) {
  std::cout << "Usage: " << programName << " <input_file> [threads]"
            << std::endl;
  std::cout << "  <input_file>  - Path to Graphviz file (e.g., graph.dot)"
            << std::endl;
  std::cout << "  [threads]     - Number of threads (0 for sequential, -1 for "
               "measurements, default: logical core count)"
            << std::endl;
  std::cout << std::endl;
}

void printJSONResults(const std::vector<std::pair<int, int>> &results,
                      int threads, long long duration) {
  std::cout << "{" << std::endl;
  std::cout << "  \"threads\": " << threads << "," << std::endl;
  std::cout << "  \"duration\": " << duration << "," << std::endl;
  std::cout << "  \"stats\": [" << std::endl;

  for (size_t i = 0; i < results.size(); ++i) {
    std::cout << "    {" << std::endl;
    std::cout << "      \"vertex\": " << i << "," << std::endl;
    std::cout << "      \"stats\": {" << std::endl;
    std::cout << "        \"neighbours\": " << results[i].first << ","
              << std::endl;
    std::cout << "        \"2-edges-neighbours\": " << results[i].second
              << std::endl;
    std::cout << "      }" << std::endl;

    if (i < results.size() - 1) {
      std::cout << "    }," << std::endl;
    } else {
      std::cout << "    }" << std::endl;
    }
  }

  std::cout << "  ]" << std::endl;
  std::cout << "}" << std::endl;
}

int main(int argc, char *argv[]) {
  if (argc < 2) {
    std::cerr << "Error: Input file not specified!" << std::endl;
    printUsage(argv[0]);
    return 1;
  }

  std::string inputFile = argv[1];
  int numThreads =
      std::thread::hardware_concurrency(); // По умолчанию - количество
                                           // логических ядер

  if (argc >= 3) {
    try {
      numThreads = std::stoi(argv[2]);
      if (numThreads < -1) {
        std::cerr << "Error: Number of threads cannot be negative!"
                  << std::endl;
        return 1;
      }
    } catch (const std::exception &e) {
      std::cerr << "Error: Invalid number of threads: " << argv[2] << std::endl;
      return 1;
    }
  }

  ParallelGraph graph;

  graph.readGraph(inputFile);

  if (graph.adj_list.empty()) {
    std::cerr << "Error: Graph is empty or could not be read" << std::endl;
    return 1;
  }

  std::vector<std::pair<int, int>> result;
  std::chrono::microseconds duration;

  if (numThreads == 0) {
    auto start = std::chrono::high_resolution_clock::now();
    result = graph.sequentialBFS();
    auto end = std::chrono::high_resolution_clock::now();
    duration =
        std::chrono::duration_cast<std::chrono::microseconds>(end - start);
  } else if (numThreads == -1) {
    std::vector<std::chrono::microseconds> durations;
    int i = 1, cnt = 0;
    while (i <= std::thread::hardware_concurrency() * 8) {
      durations.emplace_back(0);
      if (i == 1) {
        for (int j = 0; j < TESTS_AMOUNT; j++) {
          auto start = std::chrono::high_resolution_clock::now();
          result = graph.sequentialBFS();
          auto end = std::chrono::high_resolution_clock::now();
          durations[cnt] +=
              std::chrono::duration_cast<std::chrono::microseconds>(end -
                                                                    start);
        }
      } else {
        for (int j = 0; j < TESTS_AMOUNT; j++) {
          auto start = std::chrono::high_resolution_clock::now();
          result = graph.parallelBFS(i);
          auto end = std::chrono::high_resolution_clock::now();
          durations[cnt] +=
              std::chrono::duration_cast<std::chrono::microseconds>(end -
                                                                    start);
        }
      }
      durations[cnt] /= TESTS_AMOUNT;
      std::cout << i << "|" << durations[cnt].count() << std::endl;
      if (i == 1) {
        i++;
      } else {
        i *= 2;
      }
      cnt++;
    }
    return 0;
  } else {
    auto start = std::chrono::high_resolution_clock::now();
    result = graph.parallelBFS(numThreads);
    auto end = std::chrono::high_resolution_clock::now();
    duration =
        std::chrono::duration_cast<std::chrono::microseconds>(end - start);
  }

  printJSONResults(result, numThreads, duration.count());

  return 0;
}