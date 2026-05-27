package usecase

import (
	"context"
	"fmt"

	domainAuth "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/auth"
	domainDevice "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/device"
	"github.com/aldinokemal/go-whatsapp-web-multidevice/infrastructure/whatsapp"
	"github.com/aldinokemal/go-whatsapp-web-multidevice/ui/websocket"
)

type serviceDevice struct {
	manager *whatsapp.DeviceManager
	auth    domainAuth.IAuthUsecase
}

func NewDeviceService(manager *whatsapp.DeviceManager, auth domainAuth.IAuthUsecase) domainDevice.IDeviceUsecase {
	return &serviceDevice{
		manager: manager,
		auth:    auth,
	}
}

func (s *serviceDevice) ListDevices(ctx context.Context) ([]domainDevice.Device, error) {
	if s.manager == nil {
		return []domainDevice.Device{}, nil
	}

	allowedIDs, allowAll, err := s.auth.AllowedDeviceIDs(ctx)
	if err != nil {
		return nil, err
	}

	allowedSet := make(map[string]struct{}, len(allowedIDs))
	for _, id := range allowedIDs {
		allowedSet[id] = struct{}{}
	}

	var result []domainDevice.Device
	for _, inst := range s.manager.ListDevices() {
		if !allowAll {
			if _, ok := allowedSet[inst.ID()]; !ok {
				continue
			}
		}
		inst.UpdateStateFromClient()
		result = append(result, convertInstance(inst))
	}
	return result, nil
}

func (s *serviceDevice) GetDevice(ctx context.Context, deviceID string) (*domainDevice.Device, error) {
	if err := s.auth.CanAccessDevice(ctx, deviceID); err != nil {
		return nil, err
	}
	if s.manager == nil {
		return nil, fmt.Errorf("device manager not initialized")
	}
	if inst, ok := s.manager.GetDevice(deviceID); ok {
		device := convertInstance(inst)
		return &device, nil
	}
	return nil, fmt.Errorf("device %s not found", deviceID)
}

func (s *serviceDevice) AddDevice(ctx context.Context, deviceID, accountID string) (*domainDevice.Device, error) {
	resolvedAccountID, err := s.auth.ResolveAccountIDForNewDevice(ctx, accountID)
	if err != nil {
		return nil, err
	}
	if s.manager == nil {
		return nil, fmt.Errorf("device manager not initialized")
	}

	inst, err := s.manager.CreateDevice(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	if err := s.auth.BindDevice(ctx, inst.ID(), resolvedAccountID); err != nil {
		s.manager.RemoveDevice(inst.ID())
		return nil, err
	}

	device := convertInstance(inst)
	return &device, nil
}

func (s *serviceDevice) RemoveDevice(ctx context.Context, deviceID string) error {
	if err := s.auth.CanAccessDevice(ctx, deviceID); err != nil {
		return err
	}
	if err := s.auth.CanManageDevices(ctx); err != nil {
		return err
	}
	if s.manager == nil {
		return fmt.Errorf("device manager not initialized")
	}
	if err := s.auth.UnbindDevice(ctx, deviceID); err != nil {
		return err
	}
	s.manager.RemoveDevice(deviceID)
	return nil
}

func (s *serviceDevice) LoginDevice(ctx context.Context, deviceID string) error {
	if err := s.auth.CanAccessDevice(ctx, deviceID); err != nil {
		return err
	}
	return fmt.Errorf("device login per ID is not implemented yet")
}

func (s *serviceDevice) LoginDeviceWithCode(ctx context.Context, deviceID, phone string) (string, error) {
	if err := s.auth.CanAccessDevice(ctx, deviceID); err != nil {
		return "", err
	}
	return "", fmt.Errorf("device login with code is not implemented yet")
}

func (s *serviceDevice) LogoutDevice(ctx context.Context, deviceID string) error {
	if err := s.auth.CanAccessDevice(ctx, deviceID); err != nil {
		return err
	}
	if s.manager == nil {
		return fmt.Errorf("device manager not initialized")
	}

	if err := s.manager.PurgeDevice(ctx, deviceID); err != nil {
		return err
	}
	if err := s.auth.UnbindDevice(ctx, deviceID); err != nil {
		return err
	}

	var devices []domainDevice.Device
	for _, inst := range s.manager.ListDevices() {
		inst.UpdateStateFromClient()
		devices = append(devices, convertInstance(inst))
	}

	websocket.Broadcast <- websocket.BroadcastMessage{
		Code:    "DEVICE_REMOVED",
		Message: fmt.Sprintf("Device %s logged out and removed", deviceID),
		Result: map[string]any{
			"device_id": deviceID,
			"devices":   devices,
		},
	}

	return nil
}

func (s *serviceDevice) ReconnectDevice(ctx context.Context, deviceID string) error {
	if err := s.auth.CanAccessDevice(ctx, deviceID); err != nil {
		return err
	}
	if s.manager == nil {
		return fmt.Errorf("device manager not initialized")
	}
	if inst, ok := s.manager.GetDevice(deviceID); ok {
		client := inst.GetClient()
		if client == nil {
			return fmt.Errorf("device %s client not initialized", deviceID)
		}

		if client.Store == nil || client.Store.ID == nil {
			return fmt.Errorf("device %s is not logged in (session deleted)", deviceID)
		}

		client.Disconnect()
		return client.Connect()
	}
	return fmt.Errorf("device %s not found", deviceID)
}

func (s *serviceDevice) GetStatus(ctx context.Context, deviceID string) (bool, bool, error) {
	if err := s.auth.CanAccessDevice(ctx, deviceID); err != nil {
		return false, false, err
	}
	if s.manager == nil {
		return false, false, fmt.Errorf("device manager not initialized")
	}
	if inst, ok := s.manager.GetDevice(deviceID); ok {
		inst.UpdateStateFromClient()
		client := inst.GetClient()
		if client == nil {
			return false, false, nil
		}

		if client.Store == nil || client.Store.ID == nil {
			return false, false, nil
		}

		state := deriveState(inst)
		_ = state
		return client.IsConnected(), client.IsLoggedIn(), nil
	}
	return false, false, fmt.Errorf("device %s not found", deviceID)
}

func convertInstance(inst *whatsapp.DeviceInstance) domainDevice.Device {
	if inst == nil {
		return domainDevice.Device{}
	}

	state := deriveState(inst)

	return domainDevice.Device{
		ID:          inst.ID(),
		PhoneNumber: inst.PhoneNumber(),
		DisplayName: inst.DisplayName(),
		State:       state,
		JID:         inst.JID(),
		CreatedAt:   inst.CreatedAt(),
	}
}

func deriveState(inst *whatsapp.DeviceInstance) domainDevice.DeviceState {
	if inst == nil {
		return domainDevice.DeviceStateDisconnected
	}

	client := inst.GetClient()
	state := inst.State()
	if client != nil {
		if client.IsLoggedIn() {
			state = domainDevice.DeviceStateLoggedIn
		} else if client.IsConnected() {
			state = domainDevice.DeviceStateConnected
		} else {
			state = domainDevice.DeviceStateDisconnected
		}
		inst.SetState(state)
	}

	return state
}
