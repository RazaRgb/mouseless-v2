package services

import (
	mouseclick "changeme/src/mouseClick"
	"context"

	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.design/x/hotkey"
)

type BoundsService struct {
	Mini Point
	Maxi Point
	Centre Point
	cancelFunc context.CancelFunc
}

type Bounds struct {
	Mini Point
	Maxi Point
	Centre Point
}

type Point struct {
	X int
	Y int
}

func NewBoundsService() *BoundsService {
	x:= 0//application.Get().Screen.GetPrimary().WorkArea.X
	y:= 0//application.Get().Screen.GetPrimary().WorkArea.Y

	x2:= x// + application.Get().Screen.GetPrimary().Size.Width
	y2:= y// + application.Get().Screen.GetPrimary().Size.Height

	ret := BoundsService{
		Mini: Point{
			X: x,
			Y: y,
		},
		Maxi: Point{
			X: x2,
			Y: y2,
		},
	}
	return &ret
}

func (s *BoundsService) Reset(){

	x2:= application.Get().Screen.GetPrimary().Size.Width
	y2:= application.Get().Screen.GetPrimary().Size.Height
	
	s.Mini.Y = 0
	s.Mini.X = 0

	s.Maxi.X = x2
	s.Maxi.Y = y2

	s.Centre.X = (x2)/2
	s.Centre.Y = (y2)/2

}

func (s *BoundsService) UpdateBounds(cmd string){
	switch cmd {
	case "UP":
		s.Maxi.Y = s.Centre.Y
	case "DOWN":
		s.Mini.Y = s.Centre.Y
	case "LEFT":
		s.Maxi.X = s.Centre.X
	case "RIGHT":
		s.Mini.X = s.Centre.X
	}

	s.Centre.X = (s.Maxi.X + s.Mini.X)/2
	s.Centre.Y = (s.Maxi.Y + s.Mini.Y)/2
}

func (s *BoundsService)ListenForInputs() {
	ctx, cancel := context.WithCancel(context.Background())

	type shortcut struct{
		Modifiers []hotkey.Modifier
		Key hotkey.Key
		Action func(...any)
	}

	mainMods := getMainMods()
	//shiftMod := []hotkey.Modifier{hotkey.ModShift}


	const scrollamt = 1
	shortcuts := []shortcut{
		{
			Modifiers: mainMods,
			Key: hotkey.KeyF20, 
			Action: func(val ...any) {
				v, ok := val[0].(bool)
				if !ok {
					return
				}
				application.Get().Event.Emit("Engage", v)
			},
		},
		{
			Modifiers: mainMods,
			Key: hotkey.KeyF18,
			Action: func(val ...any) {
				if (len(val)!=1){
					return
				}
				down, ok := val[0].(*bool)
				if (!ok){
					return
				}
				mouseclick.ClickDrag(s.Centre.X,s.Centre.Y, *down)
				*down = !(*down);
				application.Get().Event.Emit("Drag", *down) },
		},
		{
			Modifiers: mainMods,
			Key: hotkey.KeyF14,
			Action: func(...any) {
				s.UpdateBounds("LEFT")
				application.Get().Event.Emit("Update")
			},
		},
		{
			Modifiers: mainMods,
			Key: hotkey.KeyF17,
			Action: func(...any) {
				s.UpdateBounds("RIGHT")
				application.Get().Event.Emit("Update")
			},
		},
		{
			Modifiers: mainMods,
			Key: hotkey.KeyF15,
			Action: func(...any) {
				s.UpdateBounds("DOWN")
				application.Get().Event.Emit("Update")
			},
		},
		{
			Modifiers: mainMods,
			Key: hotkey.KeyF16,
			Action: func(...any) {
				s.UpdateBounds("UP")
				application.Get().Event.Emit("Update") },
		},
		{
			Modifiers: mainMods,
			Key: hotkey.KeyF19,
		Action: func(...any) {
				mouseclick.ClickAt(s.Centre.X,s.Centre.Y)
				application.Get().Event.Emit("Done") },
		},
		{
			Modifiers: mainMods,
			Key: hotkey.KeyF13,
		Action: func(...any) {
				mouseclick.RightClickAt(s.Centre.X,s.Centre.Y)
				application.Get().Event.Emit("Done") },
		},
		{
			Modifiers: mainMods,
			Key: hotkey.Key(keyCode.F21),
		Action: func(...any) {
				mouseclick.MouseMoveAt(s.Centre.X,s.Centre.Y)
				application.Get().Event.Emit("Done") },
		},
		{
			Modifiers: mainMods,
			Key: hotkey.Key(keyCode.F22),
		Action: func(...any) {
				mouseclick.MouseMoveAt(s.Centre.X,s.Centre.Y)
				application.Get().Event.Emit("Done") },
		},

		// scrolling bindings
		{
			Modifiers: mainMods,
			Key: hotkey.Key6,
		Action: func(...any) {
				mouseclick.ScrollLeft(scrollamt)
				application.Get().Event.Emit("Done") },
		},
		{
			Modifiers: mainMods,
			Key: hotkey.Key9,
		Action: func(...any) {
				mouseclick.ScrollRight(scrollamt)
				application.Get().Event.Emit("Done") },
		},
		{
			Modifiers: mainMods,
			Key: hotkey.Key7,
		Action: func(...any) {
				mouseclick.ScrollDown(scrollamt)
				application.Get().Event.Emit("Done") },
		},
		{
			Modifiers: mainMods,
			Key: hotkey.Key8,
		Action: func(...any) {
				mouseclick.ScrollUp(scrollamt)
				application.Get().Event.Emit("Done") },
		},



	}

	for i, sc := range shortcuts {

		hk := hotkey.New(sc.Modifiers, sc.Key)

		err := hk.Register()
		if err != nil {
			cancel()
			return
		}

		if (i==0){
			go func (h *hotkey.Hotkey, action func(... any), ctx context.Context)  {
				defer func () {
					err := h.Unregister()
					if err != nil {
						cancel()
						return
					}
				}()

				keyDownChan := h.Keydown()
				keyUpChan := h.Keyup()

				val := false
				for {
					select {
						case <-keyDownChan:
							if(!val){
								val = true
								action(val)
							}
						case <-keyUpChan:
							val = false
							action(val)
						case <-ctx.Done():
							return
					}
				}

			}(hk,sc.Action, ctx)

			continue
		} else if (i==1) {
			go func (h *hotkey.Hotkey, action func(... any), ctx context.Context)  {
				defer func () {
					err := h.Unregister()
					if err != nil {
						cancel()
						return
					}
				}()

				keyPressChan := h.Keydown()
				down := false

				for {
					select {
					case <-keyPressChan :
						action(&down)
					case <-ctx.Done():
						return
					}
				}

			}(hk, sc.Action, ctx)
		} else {
			go func (h *hotkey.Hotkey, action func(... any), ctx context.Context)  {
				defer func () {
					err := h.Unregister()
					if err != nil {
						return
					}
				}()

				keyPressChan := h.Keydown()

				for {
					select {
					case <-keyPressChan :
						action()
					case <-ctx.Done():
						return
					}
				}

			}(hk, sc.Action, ctx)
		}
	}
	s.cancelFunc = cancel
}

func (s *BoundsService)GetBounds()(Bounds){
	return Bounds{
		Mini: s.Mini,
		Maxi: s.Maxi,
		Centre: s.Centre,
	}
}

func (s *BoundsService)CancelService(){
	s.cancelFunc()
}
