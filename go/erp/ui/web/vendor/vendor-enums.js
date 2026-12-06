/*
© 2025 Sharon Aicler (saichler@gmail.com)
Layer 8 Ecosystem is licensed under the Apache License, Version 2.0.
*/

// Vendor Portal Enums — subset of SCM and FIN enums relevant to vendor workflows
(function() {
    'use strict';

    var VNDR = window.VNDR = window.VNDR || {};
    var factory = Layer8EnumFactory;

    // Purchase order / blanket order status
    var PO_STATUS = factory.create([
        ['Unspecified', null, ''],
        ['Draft', 'draft', 'layer8d-status-draft'],
        ['Approved', 'approved', 'layer8d-status-active'],
        ['Sent', 'sent', 'layer8d-status-pending'],
        ['Partially Received', 'partiallyReceived', 'layer8d-status-pending'],
        ['Received', 'received', 'layer8d-status-active'],
        ['Closed', 'closed', 'layer8d-status-active'],
        ['Cancelled', 'cancelled', 'layer8d-status-inactive']
    ]);

    // Receiving order (task) status
    var TASK_STATUS = factory.create([
        ['Unspecified', null, ''],
        ['Pending', 'pending', 'layer8d-status-pending'],
        ['In Progress', 'inProgress', 'layer8d-status-pending'],
        ['Completed', 'completed', 'layer8d-status-active'],
        ['Cancelled', 'cancelled', 'layer8d-status-inactive']
    ]);

    // RFQ and return authorization status
    var REQUISITION_STATUS = factory.create([
        ['Unspecified', null, ''],
        ['Draft', 'draft', 'layer8d-status-draft'],
        ['Submitted', 'submitted', 'layer8d-status-pending'],
        ['Approved', 'approved', 'layer8d-status-active'],
        ['Rejected', 'rejected', 'layer8d-status-inactive'],
        ['Fulfilled', 'fulfilled', 'layer8d-status-active'],
        ['Cancelled', 'cancelled', 'layer8d-status-inactive']
    ]);

    // Purchase invoice status
    var INVOICE_STATUS = factory.create([
        ['Unspecified', null, ''],
        ['Draft', 'draft', 'layer8d-status-draft'],
        ['Submitted', 'submitted', 'layer8d-status-pending'],
        ['Approved', 'approved', 'layer8d-status-active'],
        ['Partially Paid', 'partiallyPaid', 'layer8d-status-pending'],
        ['Paid', 'paid', 'layer8d-status-active'],
        ['Overdue', 'overdue', 'layer8d-status-inactive'],
        ['Cancelled', 'cancelled', 'layer8d-status-inactive'],
        ['Void', 'void', 'layer8d-status-inactive']
    ]);

    // Vendor payment status
    var PAYMENT_STATUS = factory.create([
        ['Unspecified', null, ''],
        ['Pending', 'pending', 'layer8d-status-pending'],
        ['Processing', 'processing', 'layer8d-status-pending'],
        ['Completed', 'completed', 'layer8d-status-active'],
        ['Failed', 'failed', 'layer8d-status-inactive'],
        ['Cancelled', 'cancelled', 'layer8d-status-inactive'],
        ['Reversed', 'reversed', 'layer8d-status-inactive']
    ]);

    // Payment method
    var PAYMENT_METHOD = factory.simple([
        'Unspecified', 'Check', 'ACH', 'Wire', 'Credit Card', 'Cash', 'Other'
    ]);

    var createStatusRenderer = Layer8DRenderers.createStatusRenderer;
    var renderEnum = Layer8DRenderers.renderEnum;

    VNDR.enums = {
        PO_STATUS: PO_STATUS.enum,
        PO_STATUS_CLASSES: PO_STATUS.classes,
        TASK_STATUS: TASK_STATUS.enum,
        TASK_STATUS_CLASSES: TASK_STATUS.classes,
        REQUISITION_STATUS: REQUISITION_STATUS.enum,
        REQUISITION_STATUS_CLASSES: REQUISITION_STATUS.classes,
        INVOICE_STATUS: INVOICE_STATUS.enum,
        INVOICE_STATUS_CLASSES: INVOICE_STATUS.classes,
        PAYMENT_STATUS: PAYMENT_STATUS.enum,
        PAYMENT_STATUS_CLASSES: PAYMENT_STATUS.classes,
        PAYMENT_METHOD: PAYMENT_METHOD.enum
    };

    VNDR.render = {
        poStatus: createStatusRenderer(PO_STATUS.enum, PO_STATUS.classes),
        taskStatus: createStatusRenderer(TASK_STATUS.enum, TASK_STATUS.classes),
        requisitionStatus: createStatusRenderer(REQUISITION_STATUS.enum, REQUISITION_STATUS.classes),
        invoiceStatus: createStatusRenderer(INVOICE_STATUS.enum, INVOICE_STATUS.classes),
        paymentStatus: createStatusRenderer(PAYMENT_STATUS.enum, PAYMENT_STATUS.classes),
        paymentMethod: function(v) { return renderEnum(v, PAYMENT_METHOD.enum); }
    };
})();
