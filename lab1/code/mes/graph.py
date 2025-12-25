import matplotlib.pyplot as plt

def draw_graphs():
    test_sizes = []
    classic_alg_times = []
    winograd_alg_times = []
    winograd_optimized_alg_times = []

    with open("data.txt", "r") as file:
        for line in file:
            values = line.strip().split("|")
            test_sizes.append(int(values[0]))
            classic_alg_times.append(int(values[1]))
            winograd_alg_times.append(int(values[2]))
            winograd_optimized_alg_times.append(int(values[3]))

    fig = plt.figure(figsize=(16, 9))
    plot = fig.add_subplot()
    plot.plot(test_sizes, classic_alg_times, label="Стандартный алгоритм", color='black', linestyle='-')
    plot.plot(test_sizes, winograd_alg_times, label="Алгоритм Винограда", color='black', linestyle='--')
    plot.plot(test_sizes, winograd_optimized_alg_times, label="Оптимизированный алгоритм Винограда",
              color='black', linestyle='-.')
    plt.legend()
    plt.grid()
    plt.title("Временные характеристики")
    plt.ylabel("Затраченное время (нс)")
    plt.xlabel("Размер")
    plt.show()
    return

draw_graphs()