package serial

import (
	"go.bug.st/serial/enumerator"
)

// USBPorts returns the display labels and native names of USB serial ports.
func USBPorts() ([]string, map[string]string, error) {
	ports, err := enumerator.GetDetailedPortsList()
	if err != nil {
		return nil, nil, err
	}
	names := make(map[string]string)
	var labels []string
	for _, p := range ports {
		if !p.IsUSB {
			continue
		}
		label := p.Product
		if label == "" {
			label = p.Name
		}
		if _, exists := names[label]; exists {
			label += " (" + p.Name + ")"
		}
		labels = append(labels, label)
		names[label] = p.Name
	}
	return labels, names, nil
}
