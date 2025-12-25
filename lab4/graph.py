import matplotlib.pyplot as plt
import numpy as np
from collections import defaultdict

# Читаем данные из файла
filename = 'tests/test_5.txt'  # укажите имя вашего файла

# Группируем данные по количеству потоков
data_by_threads = defaultdict(list)

with open(filename, 'r') as file:
    for line_num, line in enumerate(file, 1):
        line = line.strip()
        if line and '|' in line:
            try:
                n_str, time_str = line.split('|')
                n = int(n_str.strip())
                time_ms = float(time_str.strip()) / 1000.0  # конвертируем в мс
                data_by_threads[n].append(time_ms)
            except ValueError:
                print(f"Ошибка в строке {line_num}: {line}")
                continue

# Проверяем данные
if not data_by_threads:
    print("Файл не содержит корректных данных")
    exit()

# Подготавливаем данные для гистограммы
threads = sorted(data_by_threads.keys())
max_measurements = max(len(data_by_threads[t]) for t in threads)

# Создаем массивы для группировки
group_data = []
group_labels = []

# Формируем данные для каждого измерения отдельно
for i in range(max_measurements):
    column_data = []
    for t in threads:
        if i < len(data_by_threads[t]):
            column_data.append(data_by_threads[t][i])
        else:
            column_data.append(0)  # или np.nan
    group_data.append(column_data)
    group_labels.append(f"Измерение {i+1}")

# Настройки для группировки
x = np.arange(len(threads))  # позиции для групп потоков
width = 0.8 / max_measurements  # ширина столбцов

# Строим гистограмму
plt.figure(figsize=(12, 7))

# Цвета для разных измерений
colors = ['#FF6B6B', '#4ECDC4', '#45B7D1', '#96CEB4', '#FFEAA7', '#DDA0DD']

# Рисуем столбцы для каждого измерения
bars = []
for i in range(max_measurements):
    bar = plt.bar(x + i * width - width*(max_measurements-1)/2, 
                  group_data[i], 
                  width, 
                  label=group_labels[i],
                  color=colors[i % len(colors)],
                  edgecolor='black')
    bars.append(bar)

    # Добавляем значения на столбцы
    for j, value in enumerate(group_data[i]):
        if value > 0:  # не показываем нулевые значения
            plt.text(x[j] + i * width - width*(max_measurements-1)/2, 
                    value + max([max(g) for g in group_data]) * 0.01,
                    f'{value:.2f}', 
                    ha='center', va='bottom', fontsize=9)

# Настройки графика
plt.xlabel('Количество потоков', fontsize=12, fontweight='bold')
plt.ylabel('Время выполнения (мс)', fontsize=12, fontweight='bold')
plt.title('Сравнение времени выполнения по потокам', fontsize=14, fontweight='bold')
plt.xticks(x, threads)
# plt.legend()
plt.grid(True, alpha=0.3, axis='y')

# Добавляем информацию под графиком
# plt.figtext(0.5, 0.01, 
        #    f'Всего уникальных значений потоков: {len(threads)} | Максимум измерений на поток: {max_measurements}',
        #    ha='center', fontsize=10, style='italic')

plt.tight_layout(rect=[0, 0.03, 1, 0.97])
plt.show()

# Выводим статистику
print("\n" + "="*60)
print("СТАТИСТИКА ДАННЫХ".center(60))
print("="*60)
for t in threads:
    measurements = data_by_threads[t]
    print(f"Потоков: {t:3d} | Измерений: {len(measurements):2d} | "
          f"Значения: {', '.join(f'{m:.2f} мс' for m in measurements)}")
print("="*60)