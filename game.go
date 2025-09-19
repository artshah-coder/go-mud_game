package main

import (
	"bytes"
	"fmt"
	"log"
	"reflect"
	"slices"
	"sort"
	"strings"
	"sync"
)

const (
	LOOK        = "осмотреться"
	MOVE        = "идти"
	PUTON       = "одеть"
	TAKE        = "взять"
	APPLY       = "применить"
	TALK        = "сказать"
	TALK_PLAYER = "сказать_игроку"
)

var (
	ErrPlayerExists = func(name string) error {
		return fmt.Errorf("player with name %s already exists", name)
	}
	ErrPlayerNotExist = func(name string) error {
		return fmt.Errorf("player with name %s does not exist", name)
	}

	ErrRoomExists = func(name string) error {
		return fmt.Errorf("room %s already exists", name)
	}
	ErrRoomNotExist = func(name string) error {
		return fmt.Errorf("room %s does not exist", name)
	}

	ErrItemExists = func(name string) error {
		return fmt.Errorf("item %s already exists", name)
	}
	ErrItemNotExist = func(name string) error {
		return fmt.Errorf("item %s does not exist", name)
	}
	ErrItemsNotExist = fmt.Errorf("items do not exist")

	ErrActionExists = func(name string) error {
		return fmt.Errorf("action %s already added", name)
	}
	ErrActionNotExist = func(name string) error {
		return fmt.Errorf("action %s does not exist", name)
	}

	World RoomsStorage

	kitchenLookAround = Action(func(player *Player, options ...string) string {
		result := bytes.NewBuffer([]byte("ты находишься на кухне, "))
		// player.mu.Lock()
		// defer player.mu.Unlock()
		player.CurRoom.mu.Lock()
		defer player.CurRoom.mu.Unlock()
		items, err := player.CurRoom.Items.GetAll()
		if err != nil {
			log.Println(err.Error())
		}
		allChilds := []*Item{}
		for _, item := range items {
			childs, err := item.Childs.GetAll()
			if err != nil {
				log.Println(err.Error())
			}
			allChilds = append(allChilds, childs...)
		}
		if len(allChilds) == 0 {
			result.WriteString("она пуста, ")
		} else {
			var parent *Item = nil
			for _, child := range allChilds {
				newParent := child.Parent
				if !reflect.DeepEqual(parent, newParent) {
					result.WriteString(fmt.Sprintf("на %sе ", newParent.Name))
				}
				result.WriteString(fmt.Sprintf("%s, ", child.Name))
				parent = newParent
			}
		}
		if player.Backpack == nil || player.Backpack.Quantity() == 0 {
			result.WriteString("надо собрать рюкзак и идти в универ. ")
		} else {
			result.WriteString("надо идти в универ. ")
		}
		result.WriteString("можно пройти - ")
		for i, path := range player.CurRoom.Pathes {
			if i != 0 {
				result.WriteString(", ")
			}
			result.WriteString(path)
		}
		players, err := player.CurRoom.Players.GetAll()
		if err != nil {
			log.Println(err.Error())
		}
		if len(players) > 1 {
			result.WriteString(". Кроме вас тут ещё ")
			out := 0
			for _, p := range players {
				if !reflect.DeepEqual(player, p) {
					result.WriteString(p.Name)
					out++
					if out < len(players)-1 {
						result.WriteString(", ")
					}
				}
			}
		}
		return result.String()
	})

	rmLookAround = Action(func(player *Player, options ...string) string {
		result := bytes.NewBuffer([]byte{})
		// player.mu.Lock()
		// defer player.mu.Unlock()
		player.CurRoom.mu.Lock()
		defer player.CurRoom.mu.Unlock()
		items, err := player.CurRoom.Items.GetAll()
		if err != nil {
			log.Println(err.Error())
		}
		allChilds := []*Item{}
		for _, item := range items {
			childs, err := item.Childs.GetAll()
			if err != nil {
				log.Println(err.Error())
			}
			allChilds = append(allChilds, childs...)
		}
		if len(allChilds) == 0 {
			result.WriteString("пустая комната. ")
		} else {
			var parent *Item = nil
			for i, child := range allChilds {
				newParent := child.Parent
				if !reflect.DeepEqual(parent, newParent) {
					result.WriteString(fmt.Sprintf("на %sе", newParent.Name))
					switch newParent.Name {
					case "стул":
						result.WriteString(" - ")
					default:
						result.WriteString(": ")
					}
				}
				result.WriteString(fmt.Sprintf("%s", child.Name))
				if i == len(allChilds)-1 {
					result.WriteString(". ")
				} else {
					result.WriteString(", ")
				}
				parent = newParent
			}
		}
		result.WriteString("можно пройти - ")
		for i, path := range player.CurRoom.Pathes {
			if i != 0 {
				result.WriteString(", ")
			}
			result.WriteString(path)
		}
		return result.String()
	})

	Actions = map[string]Action{
		LOOK: Action(func(player *Player, options ...string) string {
			// player.mu.Lock()
			if player.CurRoom != nil {
				// player.mu.Unlock()
				return player.CurRoom.LookAround(player, options...)
			} else {
				return fmt.Sprintf("невозможно %s", LOOK)
			}
		}),
		MOVE: Action(func(player *Player, options ...string) string {
			if len(options) < 1 {
				return "некуда идти"
			}
			player.CurRoom.mu.Lock()
			defer player.CurRoom.mu.Unlock()
			if !slices.Contains(player.CurRoom.Pathes, options[0]) {
				return fmt.Sprintf("нет пути в %s", options[0])
			}
			next, err := World.GetByName(options[0])
			if err != nil {
				log.Println(err.Error())
			}
			if next != nil {
				if next.Name == "улица" {
					exitDoor, err := player.CurRoom.Items.GetByName("дверь")
					if err != nil {
						log.Println(err.Error())
					}
					if exitDoor != nil && exitDoor.State != "открыта" {
						return "дверь закрыта"
					}
				}
				// player.mu.Lock()
				// defer player.mu.Unlock()
				next.Players.Add(player)
				if err := player.CurRoom.Players.DeleteByName(player.Name); err != nil {
					log.Println(err.Error())
				}
				player.CurRoom = next
				return next.Enter()
			}
			return "некуда идти"
		}),
		PUTON: Action(func(player *Player, options ...string) string {
			if len(options) < 1 {
				return "нечего одевать"
			}
			player.CurRoom.mu.Lock()
			defer player.CurRoom.mu.Unlock()
			// player.mu.Lock()
			// defer player.mu.Unlock()
			items, err := player.CurRoom.Items.GetAll()
			if err != nil {
				log.Println(err.Error())
			}
			for _, item := range items {
				if item.Childs == nil {
					continue
				}
				// item.mu.Lock()
				// defer item.mu.Unlock()
				child, err := item.Childs.GetByName(options[0])
				if err != nil || child == nil {
					log.Println(err.Error())
					continue
				}
				// child.mu.Lock()
				// defer child.mu.Unlock()
				if child.Name == "рюкзак" {
					if err := player.PutOnBackpack(child.Childs); err != nil {
						return "не удалось одеть рюкзак"
					}
					if err := item.Childs.DeleteByName(child.Name); err != nil {
						log.Println(err.Error())
					}
					return "вы одели: рюкзак"
				} else {
					return fmt.Sprintf("%s нельзя одеть", options[0])
				}
			}
			return fmt.Sprintf("%s отсутствует", options[0])
		}),
		TAKE: Action(func(player *Player, options ...string) string {
			if len(options) < 1 {
				return "нечего брать"
			}
			if player.Backpack == nil {
				return "некуда класть"
			}
			player.CurRoom.mu.Lock()
			defer player.CurRoom.mu.Unlock()
			item, err := player.CurRoom.Items.GetByName(options[0])
			if err != nil {
				log.Println(err.Error())
				if err.Error() == ErrItemNotExist(options[0]).Error() {
					return "нет такого"
				}
			}
			if item != nil && item.Takenable {
				if _, err := player.Backpack.Add(item); err != nil {
					log.Println(err.Error())
				}
				if err := player.CurRoom.Items.DeleteByName(item.Name); err != nil {
					log.Println(err.Error())
				}
				return fmt.Sprintf("предмет добавлен в инвентарь: %s", options[0])
			} else {
				return fmt.Sprintf("%s нельзя добавить в инвентарь", options[0])
			}
		}),
		APPLY: Action(func(player *Player, options ...string) string {
			switch len(options) {
			case 0:
				return "непонятно, что и к чему применять"
			case 1:
				return "не к чему применить"
			default:
				// player.mu.Lock()
				// defer player.mu.Unlock()
				if player.Backpack == nil {
					return fmt.Sprintf("нет предмета в инвентаре - %s", options[0])
				}
				asset, err := player.Backpack.GetByName(options[0])
				if err != nil {
					log.Println(err.Error())
					if err.Error() == ErrItemNotExist(options[0]).Error() {
						return fmt.Sprintf("нет предмета в инвентаре - %s", options[0])
					}
				}
				player.CurRoom.mu.Lock()
				defer player.CurRoom.mu.Unlock()
				item, err := player.CurRoom.Items.GetByName(options[1])
				if err != nil {
					log.Println(err.Error())
					if err.Error() == ErrItemNotExist(options[1]).Error() {
						return "не к чему применить"
					}
				}
				if asset != nil && item != nil {
					if apply, ok := asset.Applicabilities[item.Name]; ok {
						return apply(item)
					}
					return fmt.Sprintf("невозможно применить %s к %s", asset.Name, item.Name)
				}
				return "непонятно, что и к чему применять"
			}
		}),
		TALK: Action(func(player *Player, options ...string) string {
			result := bytes.NewBuffer([]byte{})
			if len(options) == 0 {
				result.WriteString(fmt.Sprintf("%s выразительно молчит, смотря на вас", player.Name))
			} else {
				result.WriteString(fmt.Sprintf("%s говорит: %s", player.Name, strings.Join(options, " ")))
			}
			players, err := player.CurRoom.Players.GetAll()
			if err != nil {
				log.Println(err.Error())
			}
			for _, player := range players {
				player.Output <- result.String()
			}
			return result.String()
		}),
		TALK_PLAYER: Action(func(player *Player, options ...string) string {
			if len(options) == 0 {
				result := fmt.Sprintf("%s выразительно молчит, смотря на вас", player.Name)
				players, err := player.CurRoom.Players.GetAll()
				if err != nil {
					log.Println(err.Error())
				}
				for _, player := range players {
					player.Output <- result
				}
				return result
			}
			buddy, err := player.CurRoom.Players.GetByName(options[0])
			if err != nil {
				log.Println(err.Error())
				if err.Error() == ErrPlayerNotExist(options[0]).Error() {
					player.Output <- "тут нет такого игрока"
				}
			}
			result := bytes.NewBuffer([]byte{})
			if buddy != nil {
				if len(options) > 1 {
					result.WriteString(fmt.Sprintf("%s говорит вам: %s", player.Name, strings.Join(options[1:], " ")))
				} else {
					result.WriteString(fmt.Sprintf("%s выразительно молчит, смотря на вас", player.Name))
				}
				buddy.Output <- result.String()
			} else {
				player.Output <- "тут нет такого игрока"
			}
			return strings.Join(options, " ")
		}),
	}
)

type Player struct {
	mu       *sync.Mutex
	Name     string
	CurRoom  *Room
	Backpack ItemsStorage
	Actions  ActionsStorage
	Output   chan string
}

func NewPlayer(name string) *Player {
	return createPlayer(name, Actions)
}

func createPlayer(name string, acts map[string]Action) *Player {
	return &Player{
		mu:      new(sync.Mutex),
		Name:    name,
		Actions: NewActionsStMem(acts),
		Output:  make(chan string),
	}
}

func (player *Player) PutOnBackpack(iSt ItemsStorage) error {
	player.Backpack = iSt
	return nil
}

func (player *Player) GetOutput() <-chan string {
	return player.Output
}

func (player *Player) HandleInput(command string) {
	cmdSlice := strings.Split(command, " ")
	if len(cmdSlice) == 0 {
		player.Output <- "неизвестная команда"
		return
	}
	// player.mu.Lock()
	// defer player.mu.Unlock()
	action, err := player.Actions.GetByName(cmdSlice[0])
	if err != nil {
		player.Output <- "неизвестная команда"
		return
	}
	if len(cmdSlice) == 1 {
		if cmdSlice[0] == TALK_PLAYER {
			action(player)
		} else {
			player.Output <- action(player)
		}
		return
	}
	if cmdSlice[0] == TALK_PLAYER {
		action(player, cmdSlice[1:]...)
	} else {
		player.Output <- action(player, cmdSlice[1:]...)
	}
}

type PlayersStorage interface {
	Add(*Player) (*Player, error)
	GetByName(string) (*Player, error)
	DeleteByName(string) error
	GetAll() ([]*Player, error)
}

type PlayersStMem struct {
	mu      *sync.Mutex
	Players map[string]*Player
}

func NewPlayersStMem() *PlayersStMem {
	return &PlayersStMem{
		mu:      new(sync.Mutex),
		Players: make(map[string]*Player),
	}
}

func (pSt *PlayersStMem) Add(player *Player) (*Player, error) {
	pSt.mu.Lock()
	defer pSt.mu.Unlock()
	if p, ok := pSt.Players[player.Name]; ok {
		return p, ErrPlayerExists(p.Name)
	}
	pSt.Players[player.Name] = player
	return player, nil
}

func (pSt *PlayersStMem) GetByName(name string) (*Player, error) {
	pSt.mu.Lock()
	defer pSt.mu.Unlock()
	if player, ok := pSt.Players[name]; ok {
		return player, nil
	}
	return nil, ErrPlayerNotExist(name)
}

func (pSt *PlayersStMem) DeleteByName(name string) error {
	pSt.mu.Lock()
	defer pSt.mu.Unlock()
	if _, ok := pSt.Players[name]; ok {
		delete(pSt.Players, name)
		return nil
	}

	return ErrPlayerNotExist(name)
}

func (pSt *PlayersStMem) GetAll() ([]*Player, error) {
	players := make([]*Player, 0, len(pSt.Players))
	pSt.mu.Lock()
	for _, player := range pSt.Players {
		players = append(players, player)
	}
	pSt.mu.Unlock()

	sort.Slice(players, func(i, j int) bool {
		return players[i].Name < players[j].Name
	})

	return players, nil
}

type Action func(player *Player, options ...string) string

type ActionsStorage interface {
	Add(string, Action) (Action, error)
	GetByName(string) (Action, error)
}

type ActionsStMem struct {
	mu      *sync.Mutex
	Actions map[string]Action
}

func NewActionsStMem(acts map[string]Action) *ActionsStMem {
	return &ActionsStMem{
		mu:      new(sync.Mutex),
		Actions: acts,
	}
}

func (aSt *ActionsStMem) Add(key string, value Action) (Action, error) {
	aSt.mu.Lock()
	defer aSt.mu.Unlock()
	if action, ok := aSt.Actions[key]; ok {
		return action, ErrActionExists(key)
	}
	aSt.Actions[key] = value
	return value, nil
}

func (aSt *ActionsStMem) GetByName(key string) (Action, error) {
	aSt.mu.Lock()
	defer aSt.mu.Unlock()
	if action, ok := aSt.Actions[key]; ok {
		return action, nil
	}
	return nil, ErrActionNotExist(key)
}

type Room struct {
	mu         *sync.Mutex
	Name       string
	Items      ItemsStorage
	Players    PlayersStorage
	Pathes     []string
	Enter      func() string
	LookAround Action
}

func NewRoom(name string, items ItemsStorage, players PlayersStorage, pathes []string,
	welcomeMessage string, lookAround Action) *Room {
	room := &Room{
		mu:         new(sync.Mutex),
		Name:       name,
		Items:      items,
		Players:    players,
		Pathes:     pathes,
		LookAround: lookAround,
	}

	room.Enter = func() string {
		message := bytes.NewBuffer([]byte(welcomeMessage))
		message.WriteString(". можно пройти - ")
		for i, path := range room.Pathes {
			if i != 0 {
				message.WriteString(", ")
			}
			message.WriteString(path)
		}
		return message.String()
	}

	return room
}

type RoomsStorage interface {
	Add(*Room) (*Room, error)
	GetByName(string) (*Room, error)
}

type RoomsStMem []*Room

func NewRoomsStMem() *RoomsStMem {
	rooms := RoomsStMem(make([]*Room, 0, 3))
	return &rooms
}

func (rSt *RoomsStMem) Add(room *Room) (*Room, error) {
	for _, r := range *rSt {
		if r.Name == room.Name {
			return r, ErrRoomExists(r.Name)
		}
	}
	*rSt = append(*rSt, room)
	return room, nil
}

func (rSt *RoomsStMem) GetByName(name string) (*Room, error) {
	for _, room := range *rSt {
		if room.Name == name {
			return room, nil
		}
	}
	return nil, ErrRoomNotExist(name)
}

type Apply func(*Item) string

type Item struct {
	mu              *sync.Mutex
	Name            string
	State           string
	Takenable       bool
	Childs          ItemsStorage
	Parent          *Item
	Applicabilities map[string]Apply
}

func NewItem(name string, state string, takenable bool, childs ItemsStorage, parent *Item,
	applicabilities map[string]Apply) *Item {
	return &Item{
		mu:              new(sync.Mutex),
		Name:            name,
		State:           state,
		Takenable:       takenable,
		Childs:          childs,
		Parent:          parent,
		Applicabilities: applicabilities,
	}
}

type ItemsStorage interface {
	Add(*Item) (*Item, error)
	BatchAdd([]*Item) error
	GetByName(string) (*Item, error)
	DeleteByName(string) error
	GetAll() ([]*Item, error)
	Quantity() int
}

type ItemsStMem struct {
	mu    *sync.Mutex
	Items map[string]*Item
}

func NewItemsStMem() *ItemsStMem {
	return &ItemsStMem{
		mu:    new(sync.Mutex),
		Items: make(map[string]*Item),
	}
}

func (iSt *ItemsStMem) Add(item *Item) (*Item, error) {
	iSt.mu.Lock()
	defer iSt.mu.Unlock()
	if i, ok := iSt.Items[item.Name]; ok {
		return i, ErrItemExists(i.Name)
	}
	iSt.Items[item.Name] = item
	return item, nil
}

func (iSt *ItemsStMem) BatchAdd(items []*Item) error {
	iSt.mu.Lock()
	defer iSt.mu.Unlock()
	for _, item := range items {
		if _, ok := iSt.Items[item.Name]; ok {
			continue
		}
		iSt.Items[item.Name] = item
	}
	return nil
}

func (iSt *ItemsStMem) GetByName(name string) (*Item, error) {
	if iSt.Quantity() == 0 {
		return nil, ErrItemNotExist(name)
	}
	iSt.mu.Lock()
	defer iSt.mu.Unlock()
	for _, item := range iSt.Items {
		if item.Name == name {
			return item, nil
		} else {
			if item.Childs != nil {
				result, err := item.Childs.GetByName(name)
				if err != nil && err.Error() != ErrItemNotExist(name).Error() {
					log.Println(err.Error())
				}
				if result != nil {
					return result, nil
				}
			}
		}
	}
	return nil, ErrItemNotExist(name)
}

func (iSt *ItemsStMem) DeleteByName(name string) error {
	if iSt.Quantity() == 0 {
		ErrItemNotExist(name)
	}
	iSt.mu.Lock()
	defer iSt.mu.Unlock()
	for _, item := range iSt.Items {
		if item.Name == name {
			delete(iSt.Items, name)
			return nil
		} else {
			if item.Childs != nil {
				err := item.Childs.DeleteByName(name)
				if err != nil && err.Error() != ErrItemNotExist(name).Error() {
					log.Println(err.Error())
				}
				if err == nil {
					return nil
				}
			}
		}
	}
	return ErrItemNotExist(name)
}

func (iSt *ItemsStMem) GetAll() ([]*Item, error) {
	items := make([]*Item, 0, len(iSt.Items))
	iSt.mu.Lock()
	defer iSt.mu.Unlock()
	for _, item := range iSt.Items {
		items = append(items, item)
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].Name < items[j].Name
	})

	if len(items) == 0 {
		return nil, ErrItemsNotExist
	}

	return items, nil
}

func (iSt *ItemsStMem) Quantity() int {
	iSt.mu.Lock()
	defer iSt.mu.Unlock()
	return len(iSt.Items)
}

func initGame() {
	World = NewRoomsStMem()

	kitchenTable := NewItem("стол", "", false, NewItemsStMem(), nil, nil)
	kitchenTable.Childs.Add(NewItem("чай", "", false, nil, kitchenTable, nil))
	kitchen := NewRoom(
		"кухня",
		NewItemsStMem(),
		NewPlayersStMem(),
		[]string{"коридор"},
		"кухня, ничего интересного",
		kitchenLookAround,
	)
	if _, err := kitchen.Items.Add(kitchenTable); err != nil {
		panic(err.Error())
	}
	if _, err := World.Add(kitchen); err != nil {
		panic(err.Error())
	}

	exitDoor := NewItem("дверь", "закрыта", false, nil, nil, nil)
	hall := NewRoom(
		"коридор",
		NewItemsStMem(),
		NewPlayersStMem(),
		[]string{"кухня", "комната", "улица"},
		"ничего интересного",
		nil,
	)
	if _, err := hall.Items.Add(exitDoor); err != nil {
		panic(err.Error())
	}
	if _, err := World.Add(hall); err != nil {
		panic(err.Error())
	}

	roomTable := NewItem("стол", "", false, NewItemsStMem(), nil, nil)
	keyApplicabilities := map[string]Apply{
		"дверь": Apply(func(door *Item) string {
			door.mu.Lock()
			defer door.mu.Unlock()
			if door.State == "" || door.State == "закрыта" {
				door.State = "открыта"
				return "дверь открыта"
			}
			door.State = "закрыта"
			return "дверь закрыта"
		}),
	}
	roomTable.Childs.BatchAdd([]*Item{
		NewItem("ключи", "", true, nil, roomTable, keyApplicabilities),
		NewItem("конспекты", "", true, nil, roomTable, nil),
	})
	roomChair := NewItem("стул", "", false, NewItemsStMem(), nil, nil)
	roomChair.Childs.Add(NewItem("рюкзак", "", true, NewItemsStMem(), roomChair, nil))
	livingRoom := NewRoom(
		"комната",
		NewItemsStMem(),
		NewPlayersStMem(),
		[]string{"коридор"},
		"ты в своей комнате",
		rmLookAround,
	)
	if err := livingRoom.Items.BatchAdd([]*Item{roomTable, roomChair}); err != nil {
		panic(err.Error())
	}
	if _, err := World.Add(livingRoom); err != nil {
		panic(err.Error())
	}

	outdoors := NewRoom(
		"улица",
		NewItemsStMem(),
		NewPlayersStMem(),
		[]string{"домой"},
		"на улице весна",
		nil,
	)
	if _, err := outdoors.Items.Add(exitDoor); err != nil {
		panic(err.Error())
	}
	if _, err := World.Add(outdoors); err != nil {
		panic(err.Error())
	}
}

func addPlayer(player *Player) {
	kitchen, err := World.GetByName("кухня")
	if err != nil {
		panic(err.Error())
	}
	if kitchen != nil {
		_, err := kitchen.Players.Add(player)
		if err != nil {
			panic(err.Error())
		}
		// player.mu.Lock()
		// defer player.mu.Unlock()
		player.CurRoom = kitchen
	}
}
