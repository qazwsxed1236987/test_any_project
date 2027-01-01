package httpapi

import (
	"net/http"

	"snackpos/internal/domain"
	"snackpos/internal/service"
)

// ---- 菜單 ----

func (a *api) getMenu(w http.ResponseWriter, r *http.Request) error {
	menu, err := a.svc.Menu(r.Context())
	return respond(a, w, http.StatusOK, menu, err)
}

// menuItemInput 與 domain.MenuItem 分開:ID 只能來自網址,不能由 body 指定。
type menuItemInput struct {
	CategoryID int64  `json:"categoryId"`
	Name       string `json:"name"`
	Price      int    `json:"price"`
	Available  bool   `json:"available"`
}

func (a *api) saveMenuItem(w http.ResponseWriter, r *http.Request, id int64, status int) error {
	var in menuItemInput
	if err := decodeJSON(w, r, &in); err != nil {
		return err
	}
	item, err := a.svc.SaveMenuItem(r.Context(), domain.MenuItem{
		ID:         id,
		CategoryID: in.CategoryID,
		Name:       in.Name,
		Price:      in.Price,
		Available:  in.Available,
	})
	return respond(a, w, status, item, err)
}

func (a *api) createMenuItem(w http.ResponseWriter, r *http.Request) error {
	return a.saveMenuItem(w, r, 0, http.StatusCreated)
}

func (a *api) updateMenuItem(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	return a.saveMenuItem(w, r, id, http.StatusOK)
}

// ---- 桌位 ----

func (a *api) listTables(w http.ResponseWriter, r *http.Request) error {
	tables, err := a.svc.Tables(r.Context())
	return respond(a, w, http.StatusOK, tables, err)
}

type tableInput struct {
	Name  string `json:"name"`
	Zone  string `json:"zone"`
	Seats int    `json:"seats"`
}

func (a *api) saveTable(w http.ResponseWriter, r *http.Request, id int64, status int) error {
	var in tableInput
	if err := decodeJSON(w, r, &in); err != nil {
		return err
	}
	table, err := a.svc.SaveTable(r.Context(), domain.Table{ID: id, Name: in.Name, Zone: in.Zone, Seats: in.Seats})
	return respond(a, w, status, table, err)
}

func (a *api) createTable(w http.ResponseWriter, r *http.Request) error {
	return a.saveTable(w, r, 0, http.StatusCreated)
}

func (a *api) updateTable(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	return a.saveTable(w, r, id, http.StatusOK)
}

func (a *api) setTableState(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var in struct {
		State domain.TableState `json:"state"`
	}
	if err := decodeJSON(w, r, &in); err != nil {
		return err
	}
	if err := a.svc.SetTableState(r.Context(), id, in.State); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// ---- 訂單 ----

func (a *api) listOrders(w http.ResponseWriter, r *http.Request) error {
	query := r.URL.Query()
	orders, err := a.svc.Orders(r.Context(), domain.OrderStatus(query.Get("status")), query.Get("date"))
	return respond(a, w, http.StatusOK, orders, err)
}

func (a *api) getOrder(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	order, err := a.svc.Order(r.Context(), id)
	return respond(a, w, http.StatusOK, order, err)
}

func (a *api) createOrder(w http.ResponseWriter, r *http.Request) error {
	var in service.OrderRequest
	if err := decodeJSON(w, r, &in); err != nil {
		return err
	}
	order, err := a.svc.CreateOrder(r.Context(), in)
	return respond(a, w, http.StatusCreated, order, err)
}

func (a *api) addItems(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var in struct {
		Items []service.ItemRequest `json:"items"`
	}
	if err := decodeJSON(w, r, &in); err != nil {
		return err
	}
	order, err := a.svc.AddItems(r.Context(), id, in.Items)
	return respond(a, w, http.StatusOK, order, err)
}

func (a *api) setItemStatus(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	itemID, err := pathID(r, "itemID")
	if err != nil {
		return err
	}
	var in struct {
		Status domain.ItemStatus `json:"status"`
	}
	if err := decodeJSON(w, r, &in); err != nil {
		return err
	}
	// 廚房可以推進製作進度,但取消餐點會改變金額,需由外場或店長操作。
	if in.Status == domain.ItemCancelled && currentUser(r).Role == domain.RoleKitchen {
		return domain.Forbidden("取消餐點請由外場人員操作")
	}
	order, err := a.svc.SetItemStatus(r.Context(), id, itemID, in.Status)
	if currentUser(r).Role == domain.RoleKitchen {
		// 廚房不能看會員資料,點數也不回傳。折抵的金額併進折扣,否則和總計相減就看得出來。
		order.Discount += order.PointsDiscount
		order.PointsUsed, order.PointsDiscount, order.PointsEarned, order.PointsBalance = 0, 0, 0, nil
	}
	return respond(a, w, http.StatusOK, order, err)
}

func (a *api) moveTable(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var in struct {
		TableID int64 `json:"tableId"`
	}
	if err := decodeJSON(w, r, &in); err != nil {
		return err
	}
	order, err := a.svc.MoveTable(r.Context(), id, in.TableID)
	return respond(a, w, http.StatusOK, order, err)
}

func (a *api) checkout(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var in domain.Payment
	if err := decodeJSON(w, r, &in); err != nil {
		return err
	}
	order, err := a.svc.Checkout(r.Context(), currentUser(r).ID, id, in)
	return respond(a, w, http.StatusOK, order, err)
}

func (a *api) cancelOrder(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	order, err := a.svc.CancelOrder(r.Context(), id)
	return respond(a, w, http.StatusOK, order, err)
}

func (a *api) kitchen(w http.ResponseWriter, r *http.Request) error {
	items, err := a.svc.Kitchen(r.Context())
	return respond(a, w, http.StatusOK, items, err)
}
