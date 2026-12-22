// Ikon Lucide (satu gaya garis, DESIGN.md §1). Impor per ikon agar bundel kecil.
import type { Component } from 'svelte';
import Bell from '@lucide/svelte/icons/bell';
import ClipboardList from '@lucide/svelte/icons/clipboard-list';
import Download from '@lucide/svelte/icons/download';
import FileText from '@lucide/svelte/icons/file-text';
import Printer from '@lucide/svelte/icons/printer';
import Wallet from '@lucide/svelte/icons/wallet';
import ChartColumn from '@lucide/svelte/icons/chart-column';
import ChevronDown from '@lucide/svelte/icons/chevron-down';
import ChevronRight from '@lucide/svelte/icons/chevron-right';
import CircleAlert from '@lucide/svelte/icons/circle-alert';
import CircleUser from '@lucide/svelte/icons/circle-user';
import Eye from '@lucide/svelte/icons/eye';
import EyeOff from '@lucide/svelte/icons/eye-off';
import Handshake from '@lucide/svelte/icons/handshake';
import House from '@lucide/svelte/icons/house';
import LayoutDashboard from '@lucide/svelte/icons/layout-dashboard';
import LoaderCircle from '@lucide/svelte/icons/loader-circle';
import LogOut from '@lucide/svelte/icons/log-out';
import MapPin from '@lucide/svelte/icons/map-pin';
import Menu from '@lucide/svelte/icons/menu';
import Rabbit from '@lucide/svelte/icons/rabbit';
import Scale from '@lucide/svelte/icons/scale';
import ScanLine from '@lucide/svelte/icons/scan-line';
import Search from '@lucide/svelte/icons/search';
import Settings from '@lucide/svelte/icons/settings';
import ShoppingCart from '@lucide/svelte/icons/shopping-cart';
import Snowflake from '@lucide/svelte/icons/snowflake';
import Stethoscope from '@lucide/svelte/icons/stethoscope';
import Users from '@lucide/svelte/icons/users';
import Warehouse from '@lucide/svelte/icons/warehouse';
import X from '@lucide/svelte/icons/x';
import Save from '@lucide/svelte/icons/save';
import Upload from '@lucide/svelte/icons/upload';
import Pencil from '@lucide/svelte/icons/pencil';
import Trash from '@lucide/svelte/icons/trash-2';
import Check from '@lucide/svelte/icons/check';
import ArrowRightLeft from '@lucide/svelte/icons/arrow-right-left';
import PanelLeftClose from '@lucide/svelte/icons/panel-left-close';
import PanelLeftOpen from '@lucide/svelte/icons/panel-left-open';
import SlidersHorizontal from '@lucide/svelte/icons/sliders-horizontal';
import RotateCcw from '@lucide/svelte/icons/rotate-ccw';
import Moon from '@lucide/svelte/icons/moon';
import Sun from '@lucide/svelte/icons/sun';

// eslint-disable-next-line @typescript-eslint/no-explicit-any
export const ICONS: Record<string, Component<any>> = {
	bell: Bell,
	'clipboard-list': ClipboardList,
	download: Download,
	'file-text': FileText,
	printer: Printer,
	wallet: Wallet,
	'chart-column': ChartColumn,
	'chevron-down': ChevronDown,
	'chevron-right': ChevronRight,
	'circle-alert': CircleAlert,
	'circle-user': CircleUser,
	eye: Eye,
	'eye-off': EyeOff,
	handshake: Handshake,
	house: House,
	'layout-dashboard': LayoutDashboard,
	'loader-circle': LoaderCircle,
	'log-out': LogOut,
	'map-pin': MapPin,
	menu: Menu,
	rabbit: Rabbit,
	scale: Scale,
	'scan-line': ScanLine,
	search: Search,
	settings: Settings,
	'shopping-cart': ShoppingCart,
	snowflake: Snowflake,
	stethoscope: Stethoscope,
	users: Users,
	warehouse: Warehouse,
	x: X,
	save: Save,
	upload: Upload,
	pencil: Pencil,
	trash: Trash,
	check: Check,
	'arrow-right-left': ArrowRightLeft,
	'panel-left-close': PanelLeftClose,
	'panel-left-open': PanelLeftOpen,
	'sliders-horizontal': SlidersHorizontal,
	'rotate-ccw': RotateCcw,
	moon: Moon,
	sun: Sun
};
