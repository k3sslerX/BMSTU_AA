import matplotlib.pyplot as plt

def draw_graphs():
    test_values = []
    rec_times = []
    nonrec_times = []

    with open("data.txt", "r") as file:
        for line in file:
            values = line.strip().split("|")
            test_values.append(int(values[0]))
            rec_times.append(int(values[1]))
            nonrec_times.append(int(values[2]))

    fig = plt.figure(figsize=(16, 9))
    plot = fig.add_subplot()
    plot.plot(test_values, rec_times, label="Рекурсивный алгоритм", color='black', linestyle='-')
    plot.plot(test_values, nonrec_times, label="Нерекурсивный алгоритм", color='black', linestyle='--')
    plt.legend()
    plt.grid()
    plt.title("Временные характеристики")
    plt.ylabel("Затраченное время (нс)")
    plt.xlabel("Число")
    plt.show()
    return

draw_graphs()