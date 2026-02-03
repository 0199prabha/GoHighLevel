//add to cart and checkout

func AddToCart(ctx context.Context, req AddToCartRequest) (error) {
	// Implementation for adding item to cart
	//check the inventory
  	 //lock on product id to avoid race condition
	 //lock:product_id
	IsqtyAvailable, err := checkInventory(req.ItemID, req.Quantity)
	if err != nil {
		return err
	}
	//calculate total price
	if !IsqtyAvailable {
		return fmt.Errorf("requested quantity not available in inventory")
	}
	totalPrice, err := calculateTotalPrice(req.ItemID, req.Quantity)
	if err != nil {
		return err
	}
	//add item to cart
	_,err:= db.ExecContext(ctx, "INSERT INTO cartItems (user_id,product_id, quantity, cartUserflag price) VALUES (?, ?, ?, ?)", req.ItemID, req.Quantity, totalPrice, req.CartFlag)
	if err != nil {
		return err
	}
	return  nil
}


//checkout cart
func CheckoutCart(ctx context.Context, req CheckoutRequest) (error) {
	// Implementation for checking out the cart
	//get all items from cart
	items, err := getCartItems(req.UserID, req.CartFlag)
	if err != nil {
		return err
	}
	//process payment
	err:= makePayment(req.UserID, items, req.PaymentMethod, req.TotalAmount)
	if err != nil {
		return err
	}
	//clear cart after successful payment
	_,err= db.ExecContext(ctx, "INSERT INTO cartItems values (?,?...)", req.UserID, req.CartFlag)
	if err != nil {
		return err
	}

	_,err:= db.ExecContext(ctx, "DELETE FROM cartItems WHERE user_id = ? AND cartUserflag = ?", req.UserID, req.CartFlag)
	if err != nil {
		return err
	}	

	//calculate the quntity of the product and update the inventory
    finalqutity, err := calculateFinalQuantity(items)
	if err != nil {
		return err
	}
	_,err:= db.ExecContext(ctx, "UPDATE products set quntity=? where prod_id = ?", req.ProductID, finalqutity)
	return nil
}


lock:cart:{cartId}