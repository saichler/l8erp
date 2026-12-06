/*
© 2025 Sharon Aicler (saichler@gmail.com)
Layer 8 Ecosystem is licensed under the Apache License, Version 2.0.
*/

// Vendor Portal Form Definitions — writable types for vendor workflows.
// Read-only detail views use module forms via Layer8DFormsModal.openViewForm().
(function() {
    'use strict';

    var VNDR = window.VNDR = window.VNDR || {};
    var f = Layer8FormFactory;

    VNDR.forms = {
        // Respond to a request for quotation
        ScmRequestForQuotation: f.form('RFQ Response', [
            f.section('RFQ Details', [
                ...f.text('rfqNumber', 'RFQ #'),
                ...f.textarea('description', 'Description'),
                ...f.textarea('notes', 'Response Notes')
            ])
        ]),

        // Update supplier collaboration
        ScmSupplierCollaboration: f.form('Supplier Collaboration', [
            f.section('Collaboration Details', [
                ...f.text('itemId', 'Item'),
                ...f.checkbox('forecastShared', 'Forecast Shared'),
                ...f.checkbox('inventoryVisible', 'Inventory Visible'),
                ...f.number('minOrderQuantity', 'Min Order Quantity'),
                ...f.number('leadTimeAgreed', 'Lead Time (days)'),
                ...f.textarea('notes', 'Notes')
            ])
        ])
    };

    VNDR.primaryKeys = {
        ScmPurchaseOrder: 'purchaseOrderId',
        ScmReceivingOrder: 'receivingOrderId',
        ScmRequestForQuotation: 'rfqId',
        ScmBlanketOrder: 'blanketOrderId',
        PurchaseInvoice: 'invoiceId',
        VendorPayment: 'paymentId',
        VendorStatement: 'statementId',
        ScmSupplierCollaboration: 'collaborationId',
        ScmSupplierScorecard: 'scorecardId',
        ScmReturnAuthorization: 'rmaId'
    };
})();
