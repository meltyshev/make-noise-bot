package game

import (
	"bytes"
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"strings"

	"github.com/meltyshev/make-noise-bot/internal/secret"
	"github.com/meltyshev/make-noise-bot/internal/store"
	"github.com/meltyshev/make-noise-bot/internal/texts"
)

var liteStatuses = map[int]dozorStatus{
	1:  {"Игра не началась.", false},
	2:  {"Неверный PIN.", false},
	3:  {"Авторизация пройдена успешно.", false},
	4:  {"Не введен код.", false},
	5:  {"Время на отправку кода вышло. Для получения следующего задания обновите страницу.", false},
	6:  {"Время на отправку кода вышло. Вы прошли все уровни.", false},
	7:  {"⚠️ Код не принят. Вы уже ввели этот составной код. Ищите другой.", false},
	8:  {"✅ Код принят. Ищите следующий составной код.", true},
	9:  {"✅ Код принят. Выполняйте следующее задание.", true},
	10: {"Игра закончена. Вы прошли все уровни.", false},
	11: {"❌ Код не принят.", false},
	12: {"Вы вводили неверный код больше 4 раз. Прием данных от Вас заблокирован на три минуты. Повторите попытку позже.", false},
	13: {"Движок остановлен организатором.", false},
	14: {"Игра вашей команды приостановлена.", false},
	15: {"Вам не запланировано следующее задание.", false},
	16: {"⚠️ Код не принят. Вы уже ввели этот код.", false},
	17: {"✅ Код принят.", true},
	18: {"Вы не можете взять подсказку.", false},
	19: {"✅ Принят финишный код.", true},
	20: {"⚠️ Код не принят. Время, отведенное на игру, вышло.", false},
	21: {"Неверная авторизация.", false},
	22: {"Заявка на игру не подана или не принята.", false},
	23: {"⚠️ Вы пытаетесь ввести уже принятый бонусный код.", false},
	24: {"✅ Принят бонусный код.", true},
	25: {"✅ Принят бонусный код. Вам начислено дополнительное бонусное время на нахождение всех бонусных кодов.", true},
	26: {"Это ложный код. За его нахождение ваша команда получила штраф.", false},
	27: {"❌ Код не принят. Вы превысили лимит попыток неправильного ввода кода. Предыдущее задание считается невзятым. Вам выдано следующее задание.", false},
	28: {"Вы превысили лимит попыток неправильного ввода кода. Предыдущее задание считается невзятым. Вам выдано следующее задание.", false},
	29: {"Это ложный код. За его нахождение ваша команда получила штраф. Вы превысили лимит попыток неправильного ввода кода. Предыдущее задание считается невзятым. Вам выдано следующее задание.", false},
	30: {"⚠️ Универсальный код не принят. Вы уже ввели этот универсальный код. Ищите другой.", false},
	31: {"⚠️ Мастер-код не принят. Вы уже ввели этот мастер-код. Ищите другой.", false},
	32: {"✅ Универсальный код принят. Ищите следующий составной код.", true},
	33: {"✅ Мастер-код принят. Ищите следующий составной код.", true},
	34: {"✅ Универсальный код принят. Выполняйте следующее задание.", true},
	35: {"✅ Мастер-код принят. Выполняйте следующее задание.", true},
	36: {"В этом задании нельзя использовать универсальный код.", false},
	37: {"Вы нашли все основные коды. Вы можете продолжать искать бонусные коды или перейти на следующий уровень.", false},
	38: {"Вы не можете отправить основной код после ввода финишного.", false},
	39: {"⚠️ Код к сквозному заданию не принят, так как истекло время его выполнения.", false},
	40: {"✅ Код принят.", true},
	41: {"❌ Код к спойлеру не принят.", false},
	42: {"Подсказка выдана.", false},
	43: {"⚠️ Данный код уже был найден вашей или другой командой. Ищите другой код.", false},
}

type lite struct {
	env  *Env
	link string
}

func newLite(g store.Game, env *Env) *lite {
	return &lite{
		env:  env,
		link: fmt.Sprintf("%s/%s/go/?pin=%s", env.LiteBaseURL, g.City, g.PIN),
	}
}

func (l *lite) Link() string { return l.link }

func (l *lite) Submit(ctx context.Context, answer Answer) AnswerResult {
	action, field := "entcod", "cod"
	if answer.Bonus {
		action, field = "spoilerCode", "spoilerCode"
	}
	// The lite engine expects multipart here, not urlencoded.
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for name, value := range map[string]string{
		"action": action,
		field:    encodeCP1251(answer.Code),
	} {
		if err := writer.WriteField(name, value); err != nil {
			return AnswerResult{Message: texts.EngineTimeout}
		}
	}
	writer.Close()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, l.link, &body)
	if err != nil {
		return AnswerResult{Message: texts.EngineTimeout}
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("User-Agent", userAgent)

	result, _ := l.env.postDozor(req, "lite-"+action, liteStatuses)
	return result
}

func (l *lite) Load(ctx context.Context) (Snapshot, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, l.link, nil)
	if err != nil {
		return nil, secret.StripURL(err)
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := l.env.HTTP.Do(req)
	if err != nil {
		return nil, secret.StripURL(err)
	}
	raw, err := readBody(resp)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("lite load: HTTP %d", resp.StatusCode)
	}

	data, _, _ := strings.Cut(decodeBody(resp, raw), "<!--BonusLevels-->")
	return &liteSnapshot{link: l.link, data: data}, nil
}
