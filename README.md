# Go Reloaded

Инструмент для редактирования текста: читает входной файл, применяет набор
правил и записывает результат в выходной файл.

## Цели
- Переиспользовать прошлые функции для автокоррекции текста.
- Соблюдать хорошие практики Go-кода.
- Добавлять тесты при изменении/расширении логики.

## Трансформации
- `(hex)` заменяет предыдущее слово (hex) на десятичное значение.
- `(bin)` заменяет предыдущее слово (bin) на десятичное значение.
- `(up)` переводит предыдущее слово в верхний регистр.
- `(low)` переводит предыдущее слово в нижний регистр.
- `(cap)` делает заглавной первую букву предыдущего слова.
- `(up|low|cap, N)` применяет регистровое изменение к `N` предыдущим словам.
- Пунктуация `. , ! ? : ;` прилегает к предыдущему слову и отделяется пробелом
  от следующего.
- Группы знаков (например, `...` или `!?`) сохраняются без пробелов.
- Одиночные кавычки сжимаются вокруг текста: `' word '` -> `'word'`.
- Артикли: `a` становится `an` перед гласным/немым `h` и наоборот.

## Требования
- Go 1.23+
- Только стандартная библиотека

## Использование
```
go run ./cmd <input.txt> <output.txt>
```
Примечания:
- Оба файла должны иметь расширение `.txt`.
- Имена входного и выходного файлов должны отличаться.

## Примеры
Вход:
```
it (cap) was the best of times, it was the worst of times (up) , it was the age
of wisdom, it was the age of foolishness (cap, 6) , it was the epoch of belief,
it was the epoch of incredulity, it was the season of Light, it was the season
of darkness, it was the spring of hope, IT WAS THE (low, 3) winter of despair.
```
Выход:
```
It was the best of times, it was the worst of TIMES, it was the age of wisdom,
It Was The Age Of Foolishness, it was the epoch of belief, it was the epoch of
incredulity, it was the season of Light, it was the season of darkness, it was
the spring of hope, it was the winter of despair.
```

Вход:
```
Simply add 42 (hex) and 10 (bin) and you will see the result is 68.
```
Выход:
```
Simply add 66 and 2 and you will see the result is 68.
```

Вход:
```
Punctuation tests are ... kinda boring ,what do you think ?
```
Выход:
```
Punctuation tests are... kinda boring, what do you think?
```
