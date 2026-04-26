// Package npd is an unofficial Go client for the Russian self-employed tax
// service "Мой налог" (lknpd.nalog.ru / НПД).
//
// Поддерживаемая функциональность:
//   - Авторизация по логину и паролю (учётная запись ЛК ФЛ ФНС).
//   - Авторизация по номеру телефона через SMS-код (start + verify).
//   - Обновление access-токена через refresh-токен.
//   - Создание и отмена (удаление) чека.
//   - Получение публичной ссылки на чек.
//   - Скачивание чека в виде []byte (PDF / JSON / печатная форма).
package npd
