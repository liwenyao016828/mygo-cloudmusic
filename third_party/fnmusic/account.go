package fnmusic

// accountActions builds the account menu for the Feiniu sidebar.
func (h *Home) accountActions() []AccountAction {
	if h.state != nil && h.state.Connecting() {
		return nil
	}
	if h.state != nil && (h.state.Connected() || h.state.Error() != nil) {
		return []AccountAction{
			{Icon: iconReload, Label: "重新连接…", Action: h.openConnection},
			{Icon: iconSignOut, Label: "断开飞牛音乐", Danger: true, Action: h.disconnect},
		}
	}
	return []AccountAction{
		{Icon: iconReload, Label: "连接飞牛音乐…", Action: h.openConnection},
	}
}
