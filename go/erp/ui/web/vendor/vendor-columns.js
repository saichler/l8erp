/*
© 2025 Sharon Aicler (saichler@gmail.com)
Layer 8 Ecosystem is licensed under the Apache License, Version 2.0.
*/

// Vendor Portal Column Definitions
(function() {
    'use strict';

    var VNDR = window.VNDR = window.VNDR || {};
    var col = Layer8ColumnFactory;
    var render = VNDR.render;

    VNDR.columns = {
        // Orders
        ScmPurchaseOrder: [
            ...col.id('purchaseOrderId'),
            ...col.col('orderNumber', 'Order #'),
            ...col.date('orderDate', 'Order Date'),
            ...col.status('status', 'Status', null, render.poStatus),
            ...col.money('totalAmount', 'Total'),
            ...col.date('expectedDelivery', 'Expected Delivery'),
            ...col.col('paymentTerms', 'Payment Terms')
        ],

        ScmReceivingOrder: [
            ...col.id('receivingOrderId'),
            ...col.col('purchaseOrderId', 'Purchase Order'),
            ...col.date('receivingDate', 'Received'),
            ...col.status('status', 'Status', null, render.taskStatus),
            ...col.col('receivedBy', 'Received By')
        ],

        ScmRequestForQuotation: [
            ...col.id('rfqId'),
            ...col.col('rfqNumber', 'RFQ #'),
            ...col.col('description', 'Description'),
            ...col.date('issueDate', 'Issued'),
            ...col.date('responseDeadline', 'Respond By'),
            ...col.status('status', 'Status', null, render.requisitionStatus)
        ],

        ScmBlanketOrder: [
            ...col.id('blanketOrderId'),
            ...col.col('orderNumber', 'Order #'),
            ...col.status('status', 'Status', null, render.poStatus),
            ...col.date('startDate', 'Start'),
            ...col.date('endDate', 'End'),
            ...col.money('maxAmount', 'Max Amount'),
            ...col.money('usedAmount', 'Used')
        ],

        // Invoices
        PurchaseInvoice: [
            ...col.id('invoiceId'),
            ...col.col('invoiceNumber', 'Invoice #'),
            ...col.date('invoiceDate', 'Date'),
            ...col.date('dueDate', 'Due Date'),
            ...col.status('status', 'Status', null, render.invoiceStatus),
            ...col.money('totalAmount', 'Total'),
            ...col.money('balanceDue', 'Balance Due')
        ],

        VendorPayment: [
            ...col.id('paymentId'),
            ...col.date('paymentDate', 'Date'),
            ...col.money('amount', 'Amount'),
            ...col.enum('paymentMethod', 'Method', null, render.paymentMethod),
            ...col.status('status', 'Status', null, render.paymentStatus),
            ...col.col('reference', 'Reference')
        ],

        VendorStatement: [
            ...col.id('statementId'),
            ...col.date('statementDate', 'Statement Date'),
            ...col.date('periodStart', 'Period Start'),
            ...col.date('periodEnd', 'Period End'),
            ...col.money('totalInvoices', 'Invoices'),
            ...col.money('totalPayments', 'Payments'),
            ...col.money('closingBalance', 'Closing Balance')
        ],

        // Collaboration
        ScmSupplierCollaboration: [
            ...col.id('collaborationId'),
            ...col.col('itemId', 'Item'),
            ...col.boolean('forecastShared', 'Forecast Shared'),
            ...col.boolean('inventoryVisible', 'Inventory Visible'),
            ...col.number('minOrderQuantity', 'Min Order Qty'),
            ...col.number('leadTimeAgreed', 'Lead Time (days)'),
            ...col.col('status', 'Status')
        ],

        ScmSupplierScorecard: [
            ...col.id('scorecardId'),
            ...col.number('qualityScore', 'Quality'),
            ...col.number('deliveryScore', 'Delivery'),
            ...col.number('priceScore', 'Price'),
            ...col.number('serviceScore', 'Service'),
            ...col.number('overallScore', 'Overall')
        ],

        // Returns
        ScmReturnAuthorization: [
            ...col.id('rmaId'),
            ...col.col('rmaNumber', 'RMA #'),
            ...col.date('returnDate', 'Return Date'),
            ...col.status('status', 'Status', null, render.requisitionStatus),
            ...col.col('reason', 'Reason'),
            ...col.money('refundAmount', 'Refund')
        ]
    };
})();
