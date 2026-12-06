package game

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/meltyshev/make-noise-bot/internal/secret"
	"github.com/meltyshev/make-noise-bot/internal/store"
)

// fixResponseRe strips leading garbage before the first "{" or "[".
var fixResponseRe = regexp.MustCompile(`^[^\{\[]*`)

var classicStatuses = map[int]dozorStatus{
	1:  {"Игра не началась.", false},
	2:  {"Неверный PIN.", false},
	3:  {"Авторизация пройдена успешно.", false},
	4:  {"Не введен код.", false},
	5:  {"Время на задание вышло. Решайте следующее задание.", false},
	7:  {"⚠️ Вы уже вводили этот код.", false},
	8:  {"✅ Код принят. Ищите следующий составной код.", true},
	9:  {"✅ Код принят. Выполняйте следующее задание.", true},
	10: {"Спасибо за игру. Игра закончена.", false},
	11: {"❌ Код не принят.", false},
	12: {"Вы вводили неверный код больше 4 раз. Прием данных от вас заблокирован на три минуты. Повторите попытку позже.", false},
	13: {"Движок остановлен организатором.", false},
	14: {"Игра вашей команды приостановлена.", false},
	15: {"Вам не запланировано следующее задание. Организатор видит, что вы бездействуете и назначит вам уровень в ближайшее время. Периодически обновляйте страницу. Время за задержку будет вычтено из вашего результата. Если новое задание не будет выдаваться длительное время, свяжитесь с организатором.", false},
	16: {"✅ Код принят.", true},
	17: {"Время на отправку кода вышло.", false},
	21: {"Акаунт заблокирован или не активирован. Выполните инструкции, высланные вам в письме-подтверждении.", false},
	22: {"Авторизация пройдена успешно.", false},
	23: {"Неверный пароль.", false},
	24: {"Неизвестный пользователь.", false},
	25: {"Ошибка авторизации.", false},
	26: {"Вы уже взяли 2 перерыва. Больше вы не можете приостанавливать игру своей команды.", false},
	27: {"Игра вашей команды приостановлена на 15 минут по решению штаба.", false},
	28: {"Вы уже дважды отказывались от заданий. Больше вы не можете завершать задания досрочно.", false},
	29: {"Вам уже выдано следующее задание.", false},
	30: {"Вам не запланировано следующее задание. Чтобы отказаться от текущего, свяжитесь с организатором и попросите его назначить вам следующий уровень.", false},
	31: {"❌ Код к сквозному бонусному заданию не принят.", false},
	32: {"✅ Код к сквозному бонусному заданию принят.", true},
	33: {"Ваше сообщение отправлено организатору.", false},
	34: {"✅ Код к сквозному бонусному заданию принят.", true},
	35: {"⚠️ Вы уже вводили этот код.", false},
	36: {"✅ Код принят.", true},
	37: {"✅ Код к сквозному бонусному заданию принят.", true},
	38: {"❌ Код не принят. Вы превысили лимит попыток неправильного ввода кода. Предыдущее задание считается невзятым. Вам выдано следующее задание.", false},
	39: {"Вы решили отказаться от выполнения задания. Вам выдано новое задание.", false},
	40: {"Это ложный код. За его нахождение ваша команда получила штраф.", false},
	41: {"Вы нашли все основные коды. Вы можете продолжать искать бонусные коды или перейти на следующий уровень.", false},
	42: {"За досрочное использование подсказки вам начислен штраф.", false},
	43: {"Вы ввели не обязательный основной код, задание уже считается выполненным. Ищите бонусные коды.", false},
	44: {"В этом задании нельзя использовать универсальный код.", false},
	45: {"Вы уже использовали универсальный код, повторное его использование невозможно.", false},
	46: {"В бонусном сквозном задании нельзя использовать универсальный код.", false},
	47: {"✅ Универсальный код принят.", true},
	48: {"✅ Универсальный код принят. Выполняйте следующее задание.", true},
	49: {"✅ Универсальный код принят.", true},
	50: {"✅ Мастер-код принят.", true},
	51: {"✅ Мастер-код принят. Выполняйте следующее задание.", true},
	52: {"✅ Мастер-код принят.", true},
	53: {"⚠️ Данный код уже был найден. Ищите другой код.", false},
	54: {"⚠️ Код к сквозному заданию не принят, так как истекло время его выполнения.", false},
	55: {"✅ Код к спойлеру принят.", true},
	56: {"❌ Код к спойлеру не принят.", false},
	57: {"У вас недостаточно прав для использования данной функции.", false},
	58: {"Игра еще не началась.", false},
}

type classic struct{ dozorSession }

func newClassic(g store.Game, env *Env) *classic {
	link := fmt.Sprintf("%s/%s/go/", env.ClassicBaseURL, g.City)
	return &classic{dozorSession{game: g, env: env, link: link}}
}

func (c *classic) Submit(ctx context.Context, answer Answer) AnswerResult {
	code := encodeCP1251(answer.Code)
	if answer.Bonus {
		return c.submitForm(ctx, url.Values{"action": {"spoilerCode"}, "spoilerCode": {code}}, "classic-spoilerCode", classicStatuses)
	}
	form := url.Values{"action": {"entcod"}, "cod": {code}}
	if answer.PinnedLevel != nil {
		form.Set("level", strconv.Itoa(*answer.PinnedLevel))
		form.Set("skvoz", "1")
	}
	return c.submitForm(ctx, form, "classic-entcod", classicStatuses)
}

func (c *classic) Load(ctx context.Context) (Snapshot, error) {
	snap, sessionSuspect, err := c.loadOnce(ctx)
	if sessionSuspect && c.relogin(ctx) {
		snap, _, err = c.loadOnce(ctx)
	}
	return snap, err
}

func (c *classic) loadOnce(ctx context.Context) (Snapshot, bool, error) {
	loadURL := fmt.Sprintf("%s?%s", c.link, url.Values{
		"s":   {c.game.Session},
		"api": {"true"},
	}.Encode())

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, loadURL, nil)
	if err != nil {
		return nil, false, secret.StripURL(err)
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.env.HTTPFollow.Do(req)
	if err != nil {
		return nil, false, secret.StripURL(err)
	}
	raw, err := readBody(resp)
	if err != nil {
		return nil, false, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("classic load: HTTP %d", resp.StatusCode)
	}

	content := decodeBody(resp, raw)
	// The engine emits invalid JSON: an unquoted null key and occasional
	// junk before the payload.
	content = strings.ReplaceAll(content, "null:{", `"null":{`)
	content = fixResponseRe.ReplaceAllString(content, "")

	decoder := json.NewDecoder(strings.NewReader(content))
	decoder.UseNumber()
	var data map[string]any
	if err := decoder.Decode(&data); err != nil {
		// Most likely an HTML login page: the session expired.
		c.env.debug("classic-load", raw)
		return nil, true, fmt.Errorf("classic load: %w", err)
	}

	snap := &classicSnapshot{link: c.link}
	if level, ok := data["level"].(map[string]any); ok && truthy(data["level"]) {
		snap.level = level
		if _, ok := asInt(level["levelNumber"]); !ok {
			c.env.debug("classic-load", raw)
			return nil, false, errors.New("classic load: unreadable levelNumber")
		}
	}
	return snap, false, nil
}
