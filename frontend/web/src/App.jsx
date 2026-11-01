import { Routes, Route, Navigate, useLocation } from 'react-router-dom'
import MainLayout from './layouts/MainLayout.jsx'
import LoginPage from './pages/auth/LoginPage.jsx'
import DashboardPage from './pages/dashboard/DashboardPage.jsx'
import PlaceholderPage from './pages/PlaceholderPage.jsx'
import RoleListPage from './pages/admin/roles/RoleListPage.jsx'
import RoleCreatePage from './pages/admin/roles/RoleCreatePage.jsx'
import RolePermissionMatrixPage from './pages/admin/roles/RolePermissionMatrixPage.jsx'
import UserRoleAssignmentPage from './pages/admin/users/UserRoleAssignmentPage.jsx'
import ProfilePage from './pages/account/ProfilePage.jsx'
import CompanyListPage from './pages/admin/companies/CompanyListPage.jsx'
import BranchListPage from './pages/admin/branches/BranchListPage.jsx'
import DepartmentListPage from './pages/admin/departments/DepartmentListPage.jsx'
import MenuManagementPage from './pages/admin/menus/MenuManagementPage.jsx'
import AuditLogPage from './pages/admin/audit/AuditLogPage.jsx'
import ChartOfAccountsPage from './pages/finance/ChartOfAccountsPage.jsx'
import JournalPage from './pages/finance/JournalPage.jsx'
import InvoicesPage from './pages/finance/InvoicesPage.jsx'
import ArApPage from './pages/finance/ArApPage.jsx'
import EmployeesPage from './pages/hr/EmployeesPage.jsx'
import AttendancePage from './pages/hr/AttendancePage.jsx'
import PayrollPage from './pages/hr/PayrollPage.jsx'
import LeavePage from './pages/hr/LeavePage.jsx'
import OvertimePage from './pages/hr/OvertimePage.jsx'
import HolidaysPage from './pages/hr/HolidaysPage.jsx'
import LeaveQuotaPage from './pages/hr/LeaveQuotaPage.jsx'
import KpiIndicatorsPage from './pages/hr/KpiIndicatorsPage.jsx'
import KpiReviewsPage from './pages/hr/KpiReviewsPage.jsx'
import CustomersPage from './pages/sales/CustomersPage.jsx'
import QuotationsPage from './pages/sales/QuotationsPage.jsx'
import SalesOrdersPage from './pages/sales/SalesOrdersPage.jsx'
import SuppliersPage from './pages/purchasing/SuppliersPage.jsx'
import RequisitionsPage from './pages/purchasing/RequisitionsPage.jsx'
import PurchaseOrdersPage from './pages/purchasing/PurchaseOrdersPage.jsx'
import ProductsPage from './pages/warehouse/ProductsPage.jsx'
import WarehousesPage from './pages/warehouse/WarehousesPage.jsx'
import StockPage from './pages/warehouse/StockPage.jsx'
import StockTransfersPage from './pages/warehouse/StockTransfersPage.jsx'
import StockOpnamePage from './pages/warehouse/StockOpnamePage.jsx'
import BomPage from './pages/production/BomPage.jsx'
import WorkOrdersPage from './pages/production/WorkOrdersPage.jsx'
import ProductionSchedulePage from './pages/production/ProductionSchedulePage.jsx'
import MachinesPage from './pages/production/MachinesPage.jsx'
import ShiftsPage from './pages/production/ShiftsPage.jsx'
import ProductionRunsPage from './pages/production/ProductionRunsPage.jsx'
import OeePage from './pages/production/OeePage.jsx'
import QualityStandardsPage from './pages/qc/QualityStandardsPage.jsx'
import QualityInspectionsPage from './pages/qc/QualityInspectionsPage.jsx'
import AssetRegisterPage from './pages/asset/AssetRegisterPage.jsx'
import MaintenanceSchedulePage from './pages/asset/MaintenanceSchedulePage.jsx'
import CalibrationPage from './pages/asset/CalibrationPage.jsx'
import DepreciationPage from './pages/asset/DepreciationPage.jsx'
import BIDashboardsPage from './pages/aibi/BIDashboardsPage.jsx'
import ExecutiveDashboardPage from './pages/bi/ExecutiveDashboardPage.jsx'
import SalesDashboardPage from './pages/bi/SalesDashboardPage.jsx'
import FinanceDashboardPage from './pages/bi/FinanceDashboardPage.jsx'
import WarehouseDashboardPage from './pages/bi/WarehouseDashboardPage.jsx'
import ManufacturingDashboardPage from './pages/bi/ManufacturingDashboardPage.jsx'
import HrDashboardPage from './pages/bi/HrDashboardPage.jsx'
import ForecastingPage from './pages/aibi/ForecastingPage.jsx'
import AnomalyDetectionPage from './pages/aibi/AnomalyDetectionPage.jsx'
import PredictiveMaintenancePage from './pages/aibi/PredictiveMaintenancePage.jsx'
import ReorderRecommendationsPage from './pages/aibi/ReorderRecommendationsPage.jsx'
import ChatbotPage from './pages/aibi/ChatbotPage.jsx'
import ChatbotQueriesPage from './pages/aibi/ChatbotQueriesPage.jsx'
import DevicesPage from './pages/iot/DevicesPage.jsx'
import ReadingsPage from './pages/iot/ReadingsPage.jsx'
import AlertsPage from './pages/iot/AlertsPage.jsx'
import SyncStatusPage from './pages/dw/SyncStatusPage.jsx'
import DataLakePage from './pages/dw/DataLakePage.jsx'
import LeadsPage from './pages/crm/LeadsPage.jsx'
import AccountsPage from './pages/crm/AccountsPage.jsx'
import ContactsPage from './pages/crm/ContactsPage.jsx'
import OpportunitiesPage from './pages/crm/OpportunitiesPage.jsx'
import ActivitiesPage from './pages/crm/ActivitiesPage.jsx'
import TicketCategoriesPage from './pages/ticketing/TicketCategoriesPage.jsx'
import TicketsPage from './pages/ticketing/TicketsPage.jsx'
import TicketCommentsPage from './pages/ticketing/TicketCommentsPage.jsx'
import OrdersPage from './pages/ecommerce/OrdersPage.jsx'
import VehiclesPage from './pages/fleet/VehiclesPage.jsx'
import DriversPage from './pages/fleet/DriversPage.jsx'
import DeliveryOrdersPage from './pages/fleet/DeliveryOrdersPage.jsx'
import ProjectsPage from './pages/project/ProjectsPage.jsx'
import TasksPage from './pages/project/TasksPage.jsx'
import TimesheetsPage from './pages/project/TimesheetsPage.jsx'
import { isAuthenticated } from './utils/auth.js'

function RequireAuth({ children }) {
  const location = useLocation()
  if (!isAuthenticated()) {
    return <Navigate to="/login" replace state={{ from: location.pathname }} />
  }
  return children
}

function App() {
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route
        element={
          <RequireAuth>
            <MainLayout />
          </RequireAuth>
        }
      >
        <Route path="/" element={<DashboardPage />} />
        <Route path="/admin/roles" element={<RoleListPage />} />
        <Route path="/admin/roles/new" element={<RoleCreatePage />} />
        <Route path="/admin/roles/:roleId/permissions" element={<RolePermissionMatrixPage />} />
        <Route path="/admin/users" element={<UserRoleAssignmentPage />} />
        <Route path="/profile" element={<ProfilePage />} />
        <Route path="/admin/companies" element={<CompanyListPage />} />
        <Route path="/admin/branches" element={<BranchListPage />} />
        <Route path="/admin/departments" element={<DepartmentListPage />} />
        <Route path="/admin/menus" element={<MenuManagementPage />} />
        <Route path="/admin/audit-logs" element={<AuditLogPage />} />
        <Route path="/finance/accounts" element={<ChartOfAccountsPage />} />
        <Route path="/finance/journal" element={<JournalPage />} />
        <Route path="/finance/invoices" element={<InvoicesPage />} />
        <Route path="/finance/ar-ap" element={<ArApPage />} />
        <Route path="/hr/employees" element={<EmployeesPage />} />
        <Route path="/hr/attendance" element={<AttendancePage />} />
        <Route path="/hr/payroll" element={<PayrollPage />} />
        <Route path="/hr/leave" element={<LeavePage />} />
        <Route path="/hr/overtime" element={<OvertimePage />} />
        <Route path="/hr/holidays" element={<HolidaysPage />} />
        <Route path="/hr/leave-quota" element={<LeaveQuotaPage />} />
        <Route path="/hr/kpi-indicators" element={<KpiIndicatorsPage />} />
        <Route path="/hr/kpi-reviews" element={<KpiReviewsPage />} />
        <Route path="/sales/customers" element={<CustomersPage />} />
        <Route path="/sales/quotations" element={<QuotationsPage />} />
        <Route path="/sales/orders" element={<SalesOrdersPage />} />
        <Route path="/purchasing/suppliers" element={<SuppliersPage />} />
        <Route path="/purchasing/requisitions" element={<RequisitionsPage />} />
        <Route path="/purchasing/orders" element={<PurchaseOrdersPage />} />
        <Route path="/warehouse/products" element={<ProductsPage />} />
        <Route path="/warehouse/warehouses" element={<WarehousesPage />} />
        <Route path="/warehouse/stock" element={<StockPage />} />
        <Route path="/warehouse/transfers" element={<StockTransfersPage />} />
        <Route path="/warehouse/opname" element={<StockOpnamePage />} />
        <Route path="/production/bom" element={<BomPage />} />
        <Route path="/production/work-orders" element={<WorkOrdersPage />} />
        <Route path="/production/schedule" element={<ProductionSchedulePage />} />
        <Route path="/production/machines" element={<MachinesPage />} />
        <Route path="/production/shifts" element={<ShiftsPage />} />
        <Route path="/production/runs" element={<ProductionRunsPage />} />
        <Route path="/production/oee" element={<OeePage />} />
        <Route path="/qc/standards" element={<QualityStandardsPage />} />
        <Route path="/qc/inspections" element={<QualityInspectionsPage />} />
        <Route path="/asset/register" element={<AssetRegisterPage />} />
        <Route path="/asset/maintenance" element={<MaintenanceSchedulePage />} />
        <Route path="/asset/calibration" element={<CalibrationPage />} />
        <Route path="/asset/depreciation" element={<DepreciationPage />} />
        <Route path="/ai-bi/dashboards" element={<BIDashboardsPage />} />
        <Route path="/bi/executive" element={<ExecutiveDashboardPage />} />
        <Route path="/bi/sales" element={<SalesDashboardPage />} />
        <Route path="/bi/finance" element={<FinanceDashboardPage />} />
        <Route path="/bi/warehouse" element={<WarehouseDashboardPage />} />
        <Route path="/bi/manufacturing" element={<ManufacturingDashboardPage />} />
        <Route path="/bi/hr" element={<HrDashboardPage />} />
        <Route path="/ai-bi/forecasting" element={<ForecastingPage />} />
        <Route path="/ai-bi/anomaly-detection" element={<AnomalyDetectionPage />} />
        <Route path="/ai-bi/predictive-maintenance" element={<PredictiveMaintenancePage />} />
        <Route path="/ai-bi/recommendations" element={<ReorderRecommendationsPage />} />
        <Route path="/ai-bi/chatbot" element={<ChatbotPage />} />
        <Route path="/ai-bi/chatbot-queries" element={<ChatbotQueriesPage />} />
        <Route path="/iot/devices" element={<DevicesPage />} />
        <Route path="/iot/readings" element={<ReadingsPage />} />
        <Route path="/iot/alerts" element={<AlertsPage />} />
        <Route path="/dw/sync-status" element={<SyncStatusPage />} />
        <Route path="/dw/data-lake" element={<DataLakePage />} />
        <Route path="/crm/leads" element={<LeadsPage />} />
        <Route path="/crm/accounts" element={<AccountsPage />} />
        <Route path="/crm/contacts" element={<ContactsPage />} />
        <Route path="/crm/opportunities" element={<OpportunitiesPage />} />
        <Route path="/crm/activities" element={<ActivitiesPage />} />
        <Route path="/ticketing/categories" element={<TicketCategoriesPage />} />
        <Route path="/ticketing/tickets" element={<TicketsPage />} />
        <Route path="/ticketing/comments" element={<TicketCommentsPage />} />
        <Route path="/ecommerce/orders" element={<OrdersPage />} />
        <Route path="/fleet/vehicles" element={<VehiclesPage />} />
        <Route path="/fleet/drivers" element={<DriversPage />} />
        <Route path="/fleet/delivery-orders" element={<DeliveryOrdersPage />} />
        <Route path="/project/projects" element={<ProjectsPage />} />
        <Route path="/project/tasks" element={<TasksPage />} />
        <Route path="/project/timesheets" element={<TimesheetsPage />} />
        <Route path="*" element={<PlaceholderPage />} />
      </Route>
    </Routes>
  )
}

export default App
