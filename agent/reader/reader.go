// Package reader wraps PC/SC card access and emits events on card insert/remove.
package reader

import (
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/ebfe/scard"
	"github.com/tnl/dip-chip-agent/apdu"
	"github.com/tnl/dip-chip-agent/tis620"
)

// CardData holds the personal data read from the DIP chip.
type CardData struct {
	CID         string  `json:"cid"`
	FirstNameTH string  `json:"firstNameTH"`
	LastNameTH  string  `json:"lastNameTH"`
	FirstNameEN string  `json:"firstNameEN"`
	LastNameEN  string  `json:"lastNameEN"`
	BirthDate   string  `json:"birthDate"`
	Gender      string  `json:"gender"`
	IssueDate   string  `json:"issueDate"`
	ExpireDate  string  `json:"expireDate"`
	Address     string  `json:"address"`
}

// EventType is the kind of card event.
type EventType string

const (
	EventInserted EventType = "card_inserted"
	EventRemoved  EventType = "card_removed"
	EventData     EventType = "card_data"
	EventError    EventType = "card_error"
)

// Event is emitted by the Reader on card state changes.
type Event struct {
	Type  EventType
	Data  *CardData
	Error error
}

// Reader monitors a PC/SC smart card reader and emits events.
type Reader struct {
	mu              sync.RWMutex
	readerConnected bool
	cardPresent     bool

	Events chan Event
}

// New creates an uninitialised Reader. Call Start() to begin monitoring.
func New() *Reader {
	return &Reader{Events: make(chan Event, 8)}
}

func (r *Reader) ReaderConnected() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.readerConnected
}

func (r *Reader) CardPresent() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.cardPresent
}

// Start launches a background goroutine that monitors the reader.
func (r *Reader) Start() {
	go r.monitor()
}

// monitor runs the PC/SC polling loop.
func (r *Reader) monitor() {
	for {
		if err := r.run(); err != nil {
			log.Printf("[Reader] %v — retrying in 3s", err)
			r.mu.Lock()
			r.readerConnected = false
			r.cardPresent = false
			r.mu.Unlock()
			time.Sleep(3 * time.Second)
		}
	}
}

func (r *Reader) run() error {
	ctx, err := scard.EstablishContext()
	if err != nil {
		return fmt.Errorf("EstablishContext: %w", err)
	}
	defer ctx.Release()

	readers, err := ctx.ListReaders()
	if err != nil || len(readers) == 0 {
		return errors.New("no smart card reader found")
	}

	readerName := readers[0]
	log.Printf("[Reader] Using reader: %s", readerName)
	r.mu.Lock()
	r.readerConnected = true
	r.mu.Unlock()

	// Build initial state slice for GetStatusChange.
	states := []scard.ReaderState{
		{Reader: readerName, CurrentState: scard.StateUnaware},
	}

	for {
		if err := ctx.GetStatusChange(states, -1); err != nil {
			return fmt.Errorf("GetStatusChange: %w", err)
		}

		rs := &states[0]
		present := rs.EventState&scard.StatePresent != 0

		r.mu.Lock()
		wasPresent := r.cardPresent
		r.cardPresent = present
		r.mu.Unlock()

		if present && !wasPresent {
			log.Println("[Reader] Card inserted")
			r.Events <- Event{Type: EventInserted}

			// Read card in a separate goroutine so the monitor loop can continue.
			go func() {
				data, err := r.ReadCard()
				if err != nil {
					log.Printf("[Reader] Read error: %v", err)
					r.Events <- Event{Type: EventError, Error: err}
					return
				}
				r.Events <- Event{Type: EventData, Data: data}
			}()
		} else if !present && wasPresent {
			log.Println("[Reader] Card removed")
			r.Events <- Event{Type: EventRemoved}
		}

		// Advance current state for the next call.
		rs.CurrentState = rs.EventState
	}
}

// ReadCard connects to the inserted card, reads all personal data, and disconnects.
func (r *Reader) ReadCard() (*CardData, error) {
	if !r.ReaderConnected() {
		return nil, errors.New("no reader connected")
	}
	if !r.CardPresent() {
		return nil, errors.New("no card present")
	}

	ctx, err := scard.EstablishContext()
	if err != nil {
		return nil, fmt.Errorf("EstablishContext: %w", err)
	}
	defer ctx.Release()

	readers, err := ctx.ListReaders()
	if err != nil || len(readers) == 0 {
		return nil, errors.New("no reader available")
	}

	card, err := ctx.Connect(readers[0], scard.ShareShared, scard.ProtocolAny)
	if err != nil {
		return nil, fmt.Errorf("Connect: %w", err)
	}
	defer card.Disconnect(scard.LeaveCard)

	// Select the Thai ID applet.
	selResp, err := card.Transmit(apdu.SelectApplet)
	if err != nil {
		return nil, fmt.Errorf("SELECT transmit: %w", err)
	}
	if !apdu.IsOK(selResp) {
		return nil, fmt.Errorf("SELECT failed: SW=%04X", apdu.SW(selResp))
	}

	read := func(f apdu.Field) ([]byte, error) {
		resp, err := card.Transmit(apdu.ReadPersonalData(f))
		if err != nil {
			return nil, fmt.Errorf("TRANSMIT at 0x%04X: %w", f.Offset, err)
		}
		if !apdu.IsOK(resp) {
			return nil, fmt.Errorf("READ at 0x%04X failed: SW=%04X", f.Offset, apdu.SW(resp))
		}
		return apdu.Data(resp), nil
	}

	cidRaw, err := read(apdu.CID)
	if err != nil {
		return nil, err
	}
	nameTHRaw, err := read(apdu.NameTH)
	if err != nil {
		return nil, err
	}
	nameENRaw, err := read(apdu.NameEN)
	if err != nil {
		return nil, err
	}
	birthRaw, err := read(apdu.BirthDate)
	if err != nil {
		return nil, err
	}
	genderRaw, err := read(apdu.Gender)
	if err != nil {
		return nil, err
	}
	issueRaw, err := read(apdu.IssueDate)
	if err != nil {
		return nil, err
	}
	expireRaw, err := read(apdu.ExpireDate)
	if err != nil {
		return nil, err
	}
	addressRaw, err := read(apdu.Address)
	if err != nil {
		return nil, err
	}

	firstNameTH, lastNameTH := parseName(tis620.Decode(nameTHRaw))
	firstNameEN, lastNameEN := parseName(strings.TrimRight(string(nameENRaw), "\x00"))

	gender := "F"
	if len(genderRaw) > 0 && genderRaw[0] == '1' {
		gender = "M"
	}

	return &CardData{
		CID:         strings.TrimSpace(string(cidRaw)),
		FirstNameTH: firstNameTH,
		LastNameTH:  lastNameTH,
		FirstNameEN: strings.TrimSpace(firstNameEN),
		LastNameEN:  strings.TrimSpace(lastNameEN),
		BirthDate:   formatDate(strings.TrimSpace(string(birthRaw))),
		Gender:      gender,
		IssueDate:   formatDate(strings.TrimSpace(string(issueRaw))),
		ExpireDate:  formatDate(strings.TrimSpace(string(expireRaw))),
		Address:     strings.ReplaceAll(tis620.Decode(addressRaw), "#", " "),
	}, nil
}

// parseName splits "Firstname#Lastname#..." into two parts.
func parseName(raw string) (string, string) {
	parts := strings.SplitN(raw, "#", 3)
	first, last := "", ""
	if len(parts) > 0 {
		first = parts[0]
	}
	if len(parts) > 1 {
		last = parts[1]
	}
	return strings.TrimSpace(first), strings.TrimSpace(last)
}

// formatDate converts YYYYMMDD → YYYY-MM-DD, or returns raw if not 8 digits.
func formatDate(raw string) string {
	if len(raw) == 8 {
		for _, c := range raw {
			if c < '0' || c > '9' {
				return raw
			}
		}
		return raw[:4] + "-" + raw[4:6] + "-" + raw[6:]
	}
	return raw
}
